import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

// Polyfill for HTMLDialogElement in JSDOM
if (typeof window !== 'undefined') {
    if (!window.HTMLDialogElement) {
        window.HTMLDialogElement = class HTMLDialogElement extends window.HTMLElement {};
    }

    if (!window.HTMLDialogElement.prototype.showModal) {
        window.HTMLDialogElement.prototype.showModal = function () {
            this.open = true;
            this.setAttribute('open', '');
        };
    }

    if (!window.HTMLDialogElement.prototype.close) {
        window.HTMLDialogElement.prototype.close = function () {
            this.open = false;
            this.removeAttribute('open');
        };
    }

    // Polyfill window.confirm and alert if not present
    window.alert = window.alert || (() => {});
    window.confirm = window.confirm || (() => true);
}

afterEach(() => {
    cleanup();
    if (typeof localStorage !== 'undefined') {
        localStorage.clear();
    }
    if (typeof sessionStorage !== 'undefined') {
        sessionStorage.clear();
    }
});
