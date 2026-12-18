import { Outlet } from 'react-router';
import NavigationBar from './Nav';
import Footer from './Footer';
import AuthDialog from './auth/AuthDialog';
import '../styles/App.css';
import '../styles/Loading.css';

export default function Layout() {
    return (
        <>
            <header className="header">
                <NavigationBar />
            </header>
            <main className="main-content">
                <Outlet />
            </main>
            <footer className="footer">
                <Footer />
            </footer>
            <AuthDialog />
        </>
    );
}
