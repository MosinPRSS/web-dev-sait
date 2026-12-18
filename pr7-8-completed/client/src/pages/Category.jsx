import { useParams } from 'react-router';
import TitlePage from '../components/TitlePage';
import CardGrid from '../components/CardGrid';
import FilterSection from '../components/filter/FilterSection';
import { Loading, ErrorBox } from '../components/Loading';
import { getProducts, toCardProducts } from '../api/catalog';
import useFetch from '../api/useFetch';

export default function Category() {
    const { slug } = useParams();
    const { data, error, loading, refetch } = useFetch(
        () => getProducts({ category: slug, limit: 50 }).then(toCardProducts),
        [slug],
    );

    // имя категории для заголовка берём из preload'а товаров
    const title = data && data.length > 0 && data[0].category ? data[0].category.name : slug;

    return (
        <>
            <TitlePage title={title} />
            {!loading && !error && data && <FilterSection totalCount={data.length} />}
            {loading && <Loading />}
            {!loading && error && <ErrorBox error={error} onRetry={refetch} />}
            {!loading && !error && data && <CardGrid products={data} />}
        </>
    );
}
