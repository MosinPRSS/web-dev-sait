import { useNavigate } from 'react-router';
import { useState } from 'react';
import '../../styles/navigation/Search.css';
import getRandomName from '../../utils/randomNames';

export default function SearchBox() {
    const [query, setQuery] = useState('');
    const navigate = useNavigate();

    const submit = (event) => {
        event.preventDefault();
        if (query.trim() === '') return;
        navigate(`/search?q=${encodeURIComponent(query.trim())}`);
    };

    return (
        <form className="search-box" onSubmit={submit}>
            <svg
                className="search-icon"
                width="18"
                height="18"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
            >
                <circle cx="11" cy="11" r="8" />
                <path d="m21 21-4.35-4.35" />
            </svg>

            <input
                type="text"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder={getRandomName()}
                className="search-input"
            />
        </form>
    );
}
