import { useParams } from 'react-router';
import TitlePage from '../components/TitlePage';
import ProductPreview from '../components/product/ProductPreview';
import ProductCheckout from '../components/product/ProductCheckout';
import ProductSpecs from '../components/product/ProductSpecs';
import { Loading, ErrorBox } from '../components/Loading';
import { getProduct } from '../api/catalog';
import useFetch from '../api/useFetch';
import '../styles/product/ProductDescription.css';

export default function Product() {
    const { slug } = useParams();
    const { data: product, error, loading, refetch } = useFetch(() => getProduct(slug), [slug]);

    if (loading) {
        return <Loading />;
    }
    if (error) {
        return <ErrorBox error={error} onRetry={refetch} />;
    }

    return (
        <>
            <TitlePage title={product.title} />
            <div className="main-content">
                <div className="product-content">
                    <ProductPreview image={product.image} name={product.title} />
                    <ProductCheckout product={product} />
                </div>
            </div>
            {product.description && (
                <>
                    <TitlePage title="Описание" />
                    <p className="product-description">{product.description}</p>
                </>
            )}
            <TitlePage title="Характеристики" />
            <ProductSpecs specs={product.attrs} />
        </>
    );
}
