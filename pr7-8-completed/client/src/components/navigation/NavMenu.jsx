import { Link } from 'react-router';
import { getCategories } from '../../api/catalog';
import useFetch from '../../api/useFetch';

export default function NavMenu() {
    const { data: categories } = useFetch(getCategories, []);
    const list = categories || [];

    return (
        <nav className="nav-menu">
            {list.length === 0 && <span className="nav-link">Загрузка категорий…</span>}
            {list.length > 0 && list.map((category) => (
                <Link key={category.slug} to={`/category/${category.slug}`} className="nav-link">
                    {category.name}
                </Link>
            ))}
        </nav>
    );
}
