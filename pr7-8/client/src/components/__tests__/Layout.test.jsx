import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter, Routes, Route } from 'react-router';
import Layout from '../Layout';
import { AuthProvider } from '../../context/AuthContext';
import { CartProvider } from '../../context/CartContext';

describe('Layout component', () => {
    it('renders Header, Main content with Outlet, Footer, and AuthDialog', () => {
        const { container } = render(
            <AuthProvider>
                <CartProvider>
                    <MemoryRouter initialEntries={['/']}>
                        <Routes>
                            <Route element={<Layout />}>
                                <Route path="/" element={<div data-testid="child-page">Child Content</div>} />
                            </Route>
                        </Routes>
                    </MemoryRouter>
                </CartProvider>
            </AuthProvider>
        );

        // Header logo
        expect(screen.getByText('Материал Экспресс')).toBeInTheDocument();
        // Child page outlet
        expect(screen.getByTestId('child-page')).toHaveTextContent('Child Content');
        // Footer placeholder
        expect(screen.getAllByText('Заглушка для Footer').length).toBeGreaterThan(0);
        // AuthDialog is present in DOM
        expect(container.querySelector('dialog.auth-dialog')).toBeInTheDocument();
    });
});
