import { Outlet } from 'react-router-dom';
import Sidebar from './Sidebar';
import TopBar from './TopBar';

export default function Layout() {
    return (
        <div className="min-h-screen bg-surface-dark">
            <Sidebar />
            <div className="ml-16 flex flex-col min-h-screen">
                <TopBar />
                <main className="flex-1 p-6">
                    <Outlet />
                </main>
            </div>
        </div>
    );
}
