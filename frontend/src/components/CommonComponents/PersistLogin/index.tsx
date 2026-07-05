import { useEffect, useState } from 'react';
import { Outlet } from 'react-router-dom';

import useAuth from '../../../hooks/useAuth';
import useRefreshToken from '../../../hooks/useRefreshToken';

const PersistLogin = () => {
  const { auth } = useAuth();
  const refresh = useRefreshToken();
  const [isLoading, setIsLoading] = useState(!auth?.accessToken);

  useEffect(() => {
    let isMounted = true;

    if (!auth?.accessToken) {
      refresh()
        .catch(() => {
          // no valid refresh cookie (or it expired) — RequireAuth will redirect to /login
        })
        .finally(() => {
          if (isMounted) setIsLoading(false);
        });
    } else {
      setIsLoading(false);
    }

    return () => {
      isMounted = false;
    };
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- run the silent refresh once on mount only
  }, []);

  if (isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-background text-muted">
        Loading…
      </div>
    );
  }

  return <Outlet />;
};

export default PersistLogin;
