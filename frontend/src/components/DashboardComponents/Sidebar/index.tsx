import { NavLink, useNavigate } from 'react-router-dom';

import { api } from '../../../services/api';
import useAuth from '../../../hooks/useAuth';

const navItems = [
  { to: '/', label: 'Home' },
  { to: '/crypto', label: 'Crypto' },
  { to: '/gold', label: 'Gold' },
  { to: '/stocks', label: 'Stocks' },
  { to: '/portfolio', label: 'Portfolio' },
  { to: '/profile', label: 'Profile' },
];

const Sidebar = () => {
  const { auth, setAuth } = useAuth();
  const navigate = useNavigate();

  const handleLogout = async () => {
    try {
      await api.post('/auth/logout');
    } catch {
      // clearing local state is enough even if the network call fails
    } finally {
      setAuth(null);
      navigate('/login', { replace: true });
    }
  };

  return (
    <aside className="flex w-56 shrink-0 flex-col border-r border-border p-4">
      <nav className="flex flex-col gap-1">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.to === '/'}
            className={({ isActive }) =>
              `rounded-md px-3 py-2 text-sm ${
                isActive ? 'bg-primary text-white' : 'text-muted hover:bg-surface'
              }`
            }
          >
            {item.label}
          </NavLink>
        ))}
      </nav>

      <div className="mt-auto border-t border-border pt-4">
        {auth?.user && (
          <p className="mb-2 truncate text-xs text-muted" title={auth.user.email}>
            {auth.user.email}
          </p>
        )}
        <button
          onClick={() => void handleLogout()}
          className="w-full rounded-md px-3 py-2 text-left text-sm text-muted hover:bg-surface"
        >
          Logout
        </button>
      </div>
    </aside>
  );
};

export default Sidebar;
