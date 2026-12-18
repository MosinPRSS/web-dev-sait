import { useSearchParams } from 'react-router';
import TitlePage from '../components/TitlePage';
import CardGrid from '../components/CardGrid';
import { Loading, ErrorBox } from '../components/Loading';
import { getProducts, toCardProducts } from '../api/catalog';
import useFetch from '../api/useFetch';

export default function Search() {
    const [params] = useSearchParams();
    const query = params.get('q') || '';

    const { data, error, loading, refetch } = useFetch(
        () => getProducts({ q: query, limit: 50 }).then(toCardProducts),
        [query],
    );

    return (
        <>
            <TitlePage title={query ? `Поиск: ${query}` : 'Поиск'} />
            {loading && <Loading />}
            {!loading && error && <ErrorBox error={error} onRetry={refetch} />}
            {!loading && !error && data && data.length === 0 && <p className="loading">Ничего не найдено</p>}
            {!loading && !error && data && data.length > 0 && <CardGrid products={data} />}
        </>
    );
}
