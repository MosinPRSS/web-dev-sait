import React from 'react';

export function Loading() {
    return <p className="loading">Загрузка…</p>;
}

export function ErrorBox({ error, onRetry }) {
    return (
        <div className="loading error-box">
            <span>Ошибка: {error}</span>
            {onRetry && (
                <button type="button" className="retry-button" onClick={onRetry}>
                    Повторить
                </button>
            )}
        </div>
    );
}
