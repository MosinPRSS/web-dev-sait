/* eslint-disable react-hooks/refs, react-hooks/set-state-in-effect */
import { useCallback, useEffect, useRef, useState } from 'react';

/**
 * Загрузка данных из API с состояниями загрузки/ошибки.
 *
 * ВАЖНО: loader передаётся стрелкой в компоненте и пересоздаётся на каждом
 * рендере, поэтому его нельзя держать в зависимостях эффекта - иначе получается
 * бесконечный цикл "fetch -> setState -> ререндер -> новый loader -> fetch".
 * Loader прячется в ref, а перезапуск выполняется через счётчик tick.
 */
export default function useFetch(loader, deps = []) {
    const loaderRef = useRef(loader);
    loaderRef.current = loader;

    const [tick, setTick] = useState(0);
    const [data, setData] = useState(null);
    const [error, setError] = useState(null);
    const [loading, setLoading] = useState(true);

    // стабильная ссылка: страницы вызывают refetch() без лишних перезапусков
    const refetch = useCallback(() => setTick((t) => t + 1), []);

    useEffect(() => {
        // alive гарантирует, что ответ от "мертвого" (unmounted) запроса не обновит state
        let alive = true;
        setLoading(true);
        setError(null);

        loaderRef
            .current()
            .then((result) => {
                if (alive) {
                    setData(result);
                    setLoading(false);
                }
            })
            .catch((err) => {
                if (alive) {
                    setError(err instanceof Error ? err.message : String(err));
                    setLoading(false);
                }
            });

        return () => {
            alive = false;
        };
    }, [tick, ...deps]);

    return { data, error, loading, refetch };
}
