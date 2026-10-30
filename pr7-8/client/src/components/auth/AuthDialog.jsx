import { useState, useRef, useEffect } from 'react';
import { useAuth } from '../../context/AuthContext';
import '../../styles/AuthDialog.css';

export default function AuthDialog() {
    const { isAuthOpen, closeAuth, authMode, setAuthMode, login, register } = useAuth();
    const dialogRef = useRef(null);

    const [name, setName] = useState('');
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [confirmPassword, setConfirmPassword] = useState('');
    const [error, setError] = useState('');
    const [loading, setLoading] = useState(false);

    // Синхронизация открытия/закрытия нативного <dialog>
    useEffect(() => {
        const dialog = dialogRef.current;
        if (!dialog) return;

        if (isAuthOpen) {
            if (!dialog.open) {
                dialog.showModal();
            }
        } else {
            if (dialog.open) {
                dialog.close();
            }
        }
    }, [isAuthOpen]);

    // Сброс формы при смене режима
    const switchMode = (mode) => {
        setAuthMode(mode);
        setError('');
    };

    // Закрытие при клике по бэкдропу
    const handleDialogClick = (e) => {
        if (e.target === dialogRef.current) {
            closeAuth();
        }
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        setError('');

        if (authMode === 'register') {
            if (!name.trim()) {
                setError('Введите фамилию и имя');
                return;
            }
            if (password !== confirmPassword) {
                setError('Пароли не совпадают');
                return;
            }
            if (password.length < 6) {
                setError('Пароль должен быть не короче 6 символов');
                return;
            }

            setLoading(true);
            try {
                await register(name.trim(), email.trim(), password);
                setName('');
                setEmail('');
                setPassword('');
                setConfirmPassword('');
            } catch (err) {
                const msg = err.message || '';
                if (msg.includes('already exists')) {
                    setError('Пользователь с таким e-mail уже зарегистрирован');
                } else if (msg.includes('invalid email')) {
                    setError('Некорректный формат e-mail');
                } else {
                    setError(msg || 'Ошибка регистрации');
                }
            } finally {
                setLoading(false);
            }
        } else {
            if (!email.trim() || !password) {
                setError('Заполните e-mail и пароль');
                return;
            }

            setLoading(true);
            try {
                await login(email.trim(), password);
                setEmail('');
                setPassword('');
            } catch (err) {
                const msg = err.message || '';
                if (msg.includes('invalid email or password') || msg.includes('401')) {
                    setError('Неверный e-mail или пароль');
                } else {
                    setError(msg || 'Ошибка входа');
                }
            } finally {
                setLoading(false);
            }
        }
    };

    return (
        <dialog
            ref={dialogRef}
            className="auth-dialog"
            onClick={handleDialogClick}
            onClose={closeAuth}
        >
            <div className="auth-dialog-card">
                <button
                    type="button"
                    className="auth-dialog-close"
                    onClick={closeAuth}
                    aria-label="Закрыть"
                >
                    ×
                </button>

                <h2 className="auth-dialog-title">
                    {authMode === 'register' ? 'Регистрация' : 'Вход'}
                </h2>

                <form className="auth-dialog-form" onSubmit={handleSubmit}>
                    {error && (
                        <div className="auth-dialog-error">
                            {error}
                        </div>
                    )}

                    {authMode === 'register' && (
                        <div className="auth-dialog-field">
                            <input
                                type="text"
                                className="auth-dialog-input"
                                placeholder="Фамилия и Имя"
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                                autoFocus
                                required
                            />
                        </div>
                    )}

                    <div className="auth-dialog-field">
                        <input
                            type="email"
                            className="auth-dialog-input"
                            placeholder="E-Mail"
                            value={email}
                            onChange={(e) => setEmail(e.target.value)}
                            autoFocus={authMode !== 'register'}
                            required
                        />
                    </div>

                    <div className="auth-dialog-field">
                        <input
                            type="password"
                            className="auth-dialog-input"
                            placeholder="Пароль"
                            value={password}
                            onChange={(e) => setPassword(e.target.value)}
                            required
                        />
                    </div>

                    {authMode === 'register' && (
                        <div className="auth-dialog-field">
                            <input
                                type="password"
                                className="auth-dialog-input"
                                placeholder="Повторите пароль"
                                value={confirmPassword}
                                onChange={(e) => setConfirmPassword(e.target.value)}
                                required
                            />
                        </div>
                    )}

                    <div className="auth-dialog-links">
                        {authMode === 'register' ? (
                            <button
                                type="button"
                                className="auth-dialog-link"
                                onClick={() => switchMode('login')}
                            >
                                Уже есть аккаунт? Войти
                            </button>
                        ) : (
                            <>
                                <button
                                    type="button"
                                    className="auth-dialog-link"
                                    onClick={() => switchMode('register')}
                                >
                                    Впервые? Зарегистрируйтесь сейчас!
                                </button>
                                <button
                                    type="button"
                                    className="auth-dialog-link"
                                    onClick={() => alert('Для сброса пароля свяжитесь с поддержкой магазина: support@material-express.ru')}
                                >
                                    Забыли пароль?
                                </button>
                            </>
                        )}
                    </div>

                    <div className="auth-dialog-actions">
                        <button
                            type="submit"
                            className="auth-dialog-submit"
                            disabled={loading}
                        >
                            {loading ? 'Загрузка...' : 'Продолжить'}
                        </button>
                    </div>
                </form>
            </div>
        </dialog>
    );
}
