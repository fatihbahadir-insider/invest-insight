import { Outlet } from 'react-router-dom';

import Sidebar from '../../components/DashboardComponents/Sidebar';

const MainLayout = () => {
  return (
    <div className="flex min-h-screen bg-background text-white">
      <Sidebar />
      <main className="flex-1 p-6">
        <Outlet />
      </main>
    </div>
  );
};

export default MainLayout;
