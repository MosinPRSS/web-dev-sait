import { Link } from 'react-router';
import { useAuth } from '../../context/AuthContext';
import { useCart } from '../../context/CartContext';

export default function NavIcons() {
    const { isAuthenticated, user, openAuth, logout } = useAuth();
    const { totalCount } = useCart();

    const handleAuthClick = () => {
        if (!isAuthenticated) {
            openAuth('login');
        } else {
            const confirmLogout = window.confirm(`Вы вошли как ${user?.name || user?.email}.\nВыйти из аккаунта?`);
            if (confirmLogout) {
                logout();
            }
        }
    };

    return (
        <div className="icons-section">
            <button
                className={`icon-btn ${isAuthenticated ? 'active' : ''}`}
                aria-label={isAuthenticated ? `Аккаунт: ${user?.name || user?.email}` : 'Войти в аккаунт'}
                title={isAuthenticated ? `Вы вошли как ${user?.name || user?.email} (нажмите для выхода)` : 'Вход / Регистрация'}
                type="button"
                onClick={handleAuthClick}
            >
                <svg
                    width="19"
                    height="19"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                >
                    <path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z" />
                </svg>
            </button>

            <button
                className="icon-btn"
                aria-label="Избранное"
                title="Избранное"
                type="button"
                onClick={() => alert('Раздел избранного в разработке')}
            >
                <svg
                    width="19"
                    height="19"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                >
                    <path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
                </svg>
            </button>

            <Link
                to="/cart"
                className="icon-btn"
                aria-label="Корзина"
                title="Ваша корзина"
            >
                <svg
                    width="19"
                    height="19"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                >
                    <circle cx="9" cy="21" r="1" />
                    <circle cx="20" cy="21" r="1" />
                    <path d="M1 1h4l2.68 13.39a2 2 0 0 0 2 1.61h9.72a2 2 0 0 0 2-1.61L23 6H6" />
                </svg>
                {totalCount > 0 && (
                    <span className="icon-badge">{totalCount}</span>
                )}
            </Link>
        </div>
    );
}
