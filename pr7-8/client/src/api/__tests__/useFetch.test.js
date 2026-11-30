import { describe, it, expect, vi } from 'vitest';
import { renderHook, waitFor, act } from '@testing-library/react';
import useFetch from '../useFetch';

describe('useFetch hook', () => {
    it('initially sets loading to true and null data', () => {
        const loader = () => new Promise(() => {}); // never resolves
        const { result } = renderHook(() => useFetch(loader, []));

        expect(result.current.loading).toBe(true);
        expect(result.current.data).toBeNull();
        expect(result.current.error).toBeNull();
    });

    it('successfully loads data and sets loading to false', async () => {
        const mockData = [{ id: 1, name: 'Product 1' }];
        const loader = vi.fn().mockResolvedValue(mockData);

        const { result } = renderHook(() => useFetch(loader, []));

        await waitFor(() => {
            expect(result.current.loading).toBe(false);
        });

        expect(result.current.data).toEqual(mockData);
        expect(result.current.error).toBeNull();
    });

    it('sets error state when loader rejects', async () => {
        const loader = vi.fn().mockRejectedValue(new Error('Network error'));

        const { result } = renderHook(() => useFetch(loader, []));

        await waitFor(() => {
            expect(result.current.loading).toBe(false);
        });

        expect(result.current.data).toBeNull();
        expect(result.current.error).toBe('Network error');
    });

    it('triggers refetch when refetch function is called', async () => {
        let count = 0;
        const loader = vi.fn().mockImplementation(() => Promise.resolve(++count));

        const { result } = renderHook(() => useFetch(loader, []));

        await waitFor(() => {
            expect(result.current.data).toBe(1);
        });

        act(() => {
            result.current.refetch();
        });

        await waitFor(() => {
            expect(result.current.data).toBe(2);
        });
    });
});
