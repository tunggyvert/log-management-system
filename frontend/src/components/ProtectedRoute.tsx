import { Navigate } from 'react-router-dom';
import { useAuthStore } from '../stateManage/authStore';

interface Props {
    children: React.ReactNode;
    requiredRole?: 'admin' | 'viewer';
}

export default function ProtectedRoute({ children, requiredRole }: Props) {
    const { isAuthenticated, user } = useAuthStore();

    if (!isAuthenticated) {
        return <Navigate to="/login" replace />;
    }

    if (requiredRole && user?.role !== requiredRole) {
        return <Navigate to="/dashboard" replace />;
    }

    return <>{children}</>;
}
