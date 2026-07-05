import { Route, Routes } from 'react-router-dom';
import { Toaster } from 'react-hot-toast';

import PersistLogin from './components/CommonComponents/PersistLogin';
import RequireAuth from './components/CommonComponents/RequireAuth';
import AuthLayout from './layouts/AuthLayout';
import MainLayout from './layouts/MainLayout';
import Login from './views/Login';
import Register from './views/Register';
import Home from './views/Home';
import Crypto from './views/Crypto';
import Gold from './views/Gold';
import Stocks from './views/Stocks';
import Portfolio from './views/Portfolio';
import Profile from './views/Profile';
import NotFound from './views/NotFound';
import Unauthorized from './views/Unauthorized';

function App() {
  return (
    <>
      <Toaster position="top-right" />
      <Routes>
        <Route element={<PersistLogin />}>
          <Route element={<AuthLayout />}>
            <Route path="/login" element={<Login />} />
            <Route path="/register" element={<Register />} />
          </Route>

          <Route path="/unauthorized" element={<Unauthorized />} />

          <Route element={<RequireAuth />}>
            <Route element={<MainLayout />}>
              <Route path="/" element={<Home />} />
              <Route path="/crypto" element={<Crypto />} />
              <Route path="/gold" element={<Gold />} />
              <Route path="/stocks" element={<Stocks />} />
              <Route path="/portfolio" element={<Portfolio />} />
              <Route path="/profile" element={<Profile />} />
            </Route>
          </Route>
        </Route>

        <Route path="*" element={<NotFound />} />
      </Routes>
    </>
  );
}

export default App;
