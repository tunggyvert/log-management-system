package handler

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"ingests/models"
)

type SyslogHandler struct {
	port       int
	tenantID   string
	eventChan  chan<- models.IngestEvent
	bufferPool sync.Pool
}

func NewSyslogHandler(port int, defaultTenantID string, eventChan chan<- models.IngestEvent) *SyslogHandler {
	return &SyslogHandler{
		port:      port,
		tenantID:  defaultTenantID,
		eventChan: eventChan,
		bufferPool: sync.Pool{
			New: func() interface{} {
				// Allocate 4KB buffer for UDP packet
				b := make([]byte, 4096)
				return &b
			},
		},
	}
}

func (h *SyslogHandler) Start() error {
	//Setup UDP Listener
	addr := net.UDPAddr{
		Port: h.port,
		IP:   net.ParseIP("0.0.0.0"),
	}

	udpConn, err := net.ListenUDP("udp", &addr)
	if err != nil {
		return fmt.Errorf("failed to listen UDP: %w", err)
	}

	log.Printf("[Syslog Handler] Listening on UDP port %d for Tenant %s", h.port, h.tenantID)
	go h.listenUDP(udpConn)

	//Setup TCP Listener
	tcpAddr := fmt.Sprintf("0.0.0.0:%d", h.port)
	tcpListener, err := net.Listen("tcp", tcpAddr)
	if err != nil {
		return fmt.Errorf("failed to listen TCP: %w", err)
	}

	log.Printf("[Syslog Handler] Listening on TCP port %d for Tenant %s", h.port, h.tenantID)
	go h.listenTCP(tcpListener)

	return nil
}

func (h *SyslogHandler) listenUDP(conn *net.UDPConn) {
	defer conn.Close()
	for {
		// Acquire buffer from pool instead of wasting RAM with 'make([]byte)' each packet
		bufPtr := h.bufferPool.Get().(*[]byte)
		buffer := *bufPtr

		// Prevent hanging indefinitely when trying to stop the server (optional fallback)
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))

		n, _, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				// Timeout is normal, loop again
				h.bufferPool.Put(bufPtr)
				continue
			}
			log.Printf("[Syslog Handler] UDP Read error: %v", err)
			h.bufferPool.Put(bufPtr) // Return buffer to avoid memory leak
			continue
		}

		if n > 0 {
			// Must copy the data because we are returning the buffer back to the pool immediately,
			// and the worker will parse this slice later asynchronously!
			payload := make([]byte, n)
			copy(payload, buffer[:n])

			select {
			case h.eventChan <- models.IngestEvent{
				TenantID: h.tenantID,
				Source:   "syslog", // Default format for UDP 514
				Payload:  payload,
			}:
				// Sent to worker pool channel success
			default:
				log.Printf("[Syslog Handler] WARN: Queue full, dropping UDP syslog packet")
			}
		}

		// Recycle the buffer
		h.bufferPool.Put(bufPtr)
	}
}

func (h *SyslogHandler) listenTCP(listener net.Listener) {
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[Syslog Handler] TCP Accept error: %v", err)
			continue
		}
		// Handle each TCP connection in a new goroutine
		go h.handleTCPConnection(conn)
	}
}

func (h *SyslogHandler) handleTCPConnection(conn net.Conn) {
	defer conn.Close()
	// Read line by line using bufio.Scanner (Default max line length is 64KB)
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		rawBytes := scanner.Bytes()
		if len(rawBytes) == 0 {
			continue
		}

		// Copy bytes before sending to channel to prevent scanner from overwriting buffer
		payload := make([]byte, len(rawBytes))
		copy(payload, rawBytes)

		select {
		case h.eventChan <- models.IngestEvent{
			TenantID: h.tenantID,
			Source:   "syslog",
			Payload:  payload,
		}:
		default:
			log.Printf("[Syslog Handler] WARN: Queue full, dropping TCP syslog packet")
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("[Syslog Handler] TCP scanner error: %v", err)
	}
}
