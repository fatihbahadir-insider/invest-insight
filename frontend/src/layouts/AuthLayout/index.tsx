import { Outlet } from 'react-router-dom';

const AuthLayout = () => {
  return (
    <div className="flex min-h-screen items-center justify-center bg-background">
      <div className="w-full max-w-md rounded-lg border border-border bg-surface p-8">
        <Outlet />
      </div>
    </div>
  );
};

export default AuthLayout;
