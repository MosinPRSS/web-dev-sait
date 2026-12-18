import TitlePage from '../components/TitlePage';
import CardGrid from '../components/CardGrid';
import { Loading, ErrorBox } from '../components/Loading';
import { getProducts, toCardProducts } from '../api/catalog';
import useFetch from '../api/useFetch';

export default function Home() {
    const { data, error, loading, refetch } = useFetch(() => getProducts({ limit: 8 }).then(toCardProducts), []);

    return (
        <>
            <TitlePage title="Рекомендуем" />
            {loading && <Loading />}
            {!loading && error && <ErrorBox error={error} onRetry={refetch} />}
            {!loading && !error && data && <CardGrid products={data} />}
        </>
    );
}
