/* eslint-disable react-refresh/only-export-components */
import { createContext, useContext, useEffect, useState, useCallback } from 'react';
import { getMeApi, loginApi, registerApi, logoutApi } from '../api/auth';
import { getToken } from '../api/client';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
    const [user, setUser] = useState(null);
    const [loading, setLoading] = useState(() => Boolean(getToken()));
    const [isAuthOpen, setIsAuthOpen] = useState(false);
    const [authMode, setAuthMode] = useState('login'); // 'login' | 'register'

    // Проверяем существующий токен при загрузке приложения
    useEffect(() => {
        const token = getToken();
        if (!token) return;

        getMeApi()
            .then((data) => {
                setUser(data);
            })
            .catch(() => {
                logoutApi();
                setUser(null);
            })
            .finally(() => {
                setLoading(false);
            });
    }, []);

    const openAuth = useCallback((mode = 'login') => {
        setAuthMode(mode);
        setIsAuthOpen(true);
    }, []);

    const closeAuth = useCallback(() => {
        setIsAuthOpen(false);
    }, []);

    const login = useCallback(async (email, password) => {
        const resp = await loginApi({ email, password });
        setUser(resp.user);
        setIsAuthOpen(false);
        return resp;
    }, []);

    const register = useCallback(async (name, email, password) => {
        const resp = await registerApi({ name, email, password });
        setUser(resp.user);
        setIsAuthOpen(false);
        return resp;
    }, []);

    const logout = useCallback(() => {
        logoutApi();
        setUser(null);
    }, []);

    const value = {
        user,
        loading,
        isAuthenticated: Boolean(user),
        isAuthOpen,
        authMode,
        setAuthMode,
        openAuth,
        closeAuth,
        login,
        register,
        logout,
    };

    return (
        <AuthContext.Provider value={value}>
            {children}
        </AuthContext.Provider>
    );
}

export function useAuth() {
    const context = useContext(AuthContext);
    if (!context) {
        throw new Error('useAuth must be used within an AuthProvider');
    }
    return context;
}
