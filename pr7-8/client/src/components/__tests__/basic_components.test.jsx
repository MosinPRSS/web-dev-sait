import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import TitlePage from '../TitlePage';
import { Loading, ErrorBox } from '../Loading';
import Logo from '../navigation/Logo';
import Footer from '../Footer';
import ProductSpecs from '../product/ProductSpecs';
import ProductPreview from '../product/ProductPreview';

describe('Basic UI Components', () => {
    describe('TitlePage', () => {
        it('renders given title text', () => {
            render(<TitlePage title="Рекомендуем" />);
            expect(screen.getByText('Рекомендуем')).toBeInTheDocument();
        });
    });

    describe('Loading and ErrorBox', () => {
        it('renders loading text', () => {
            render(<Loading />);
            expect(screen.getByText('Загрузка…')).toBeInTheDocument();
        });

        it('renders error message and calls onRetry when clicked', async () => {
            const onRetry = vi.fn();
            const user = userEvent.setup();

            render(<ErrorBox error="Не удалось загрузить данные" onRetry={onRetry} />);

            expect(screen.getByText('Ошибка: Не удалось загрузить данные')).toBeInTheDocument();
            const retryBtn = screen.getByRole('button', { name: 'Повторить' });
            await user.click(retryBtn);
            expect(onRetry).toHaveBeenCalledTimes(1);
        });

        it('renders ErrorBox without retry button if onRetry not provided', () => {
            render(<ErrorBox error="Ошибка без повтора" />);
            expect(screen.getByText('Ошибка: Ошибка без повтора')).toBeInTheDocument();
            expect(screen.queryByRole('button')).not.toBeInTheDocument();
        });
    });

    describe('Logo', () => {
        it('renders logo title and slogan linking to /', () => {
            render(
                <MemoryRouter>
                    <Logo />
                </MemoryRouter>
            );

            expect(screen.getByText('Материал Экспресс')).toBeInTheDocument();
            expect(screen.getByText(/Стройматериалы и инструменты/)).toBeInTheDocument();
            expect(screen.getByRole('link')).toHaveAttribute('href', '/');
        });
    });

    describe('Footer', () => {
        it('renders all 4 footer columns with placeholders', () => {
            render(<Footer />);
            const footers = screen.getAllByText('Заглушка для Footer');
            expect(footers.length).toBeGreaterThan(10);
        });
    });

    describe('ProductSpecs', () => {
        it('renders custom specifications correctly', () => {
            const specs = [
                { id: 1, name: 'Мощность', value: '2100 Вт' },
                { id: 2, name: 'Вес', value: '7.8 кг' },
            ];
            render(<ProductSpecs specs={specs} />);
            expect(screen.getByText('Мощность')).toBeInTheDocument();
            expect(screen.getByText('2100 Вт')).toBeInTheDocument();
            expect(screen.getByText('Вес')).toBeInTheDocument();
            expect(screen.getByText('7.8 кг')).toBeInTheDocument();
        });

        it('falls back to default MOCK_SPECS when no specs passed', () => {
            render(<ProductSpecs />);
            expect(screen.getByText('Мощность')).toBeInTheDocument();
            expect(screen.getByText('Диаметр диска')).toBeInTheDocument();
        });
    });

    describe('ProductPreview', () => {
        it('renders main image and preview gallery', () => {
            const images = [
                { url: '/media/pila-1.png' },
                { url: '/media/pila-2.png' },
                { url: '/media/pila-3.png' },
            ];
            render(<ProductPreview image="/media/pila-1.png" images={images} name="Циркулярная пила" />);
            const renderedImages = screen.getAllByRole('img');
            expect(renderedImages.length).toBe(4); // 3 previews + 1 big main image
            expect(renderedImages[3]).toHaveAttribute('src', '/media/pila-1.png');
        });

        it('renders fallback when no image provided', () => {
            render(<ProductPreview image={null} images={[]} />);
            expect(screen.getByText('Фото отсутствует')).toBeInTheDocument();
        });
    });
});
