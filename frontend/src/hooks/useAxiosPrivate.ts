import { useEffect } from 'react';
import type { InternalAxiosRequestConfig } from 'axios';

import { apiPrivate } from '../services/api';
import useAuth from './useAuth';
import useRefreshToken from './useRefreshToken';

interface RetriableRequestConfig extends InternalAxiosRequestConfig {
  sent?: boolean;
}

const useAxiosPrivate = () => {
  const { auth } = useAuth();
  const refresh = useRefreshToken();

  useEffect(() => {
    const requestIntercept = apiPrivate.interceptors.request.use((config) => {
      if (!config.headers.Authorization && auth?.accessToken) {
        config.headers.Authorization = `Bearer ${auth.accessToken}`;
      }
      return config;
    });

    const responseIntercept = apiPrivate.interceptors.response.use(
      (response) => response,
      async (error) => {
        const prevRequest = error?.config as RetriableRequestConfig | undefined;
        if (error?.response?.status === 401 && prevRequest && !prevRequest.sent) {
          prevRequest.sent = true;
          const newAccessToken = await refresh();
          prevRequest.headers.Authorization = `Bearer ${newAccessToken}`;
          return apiPrivate(prevRequest);
        }
        return Promise.reject(error);
      },
    );

    return () => {
      apiPrivate.interceptors.request.eject(requestIntercept);
      apiPrivate.interceptors.response.eject(responseIntercept);
    };
  }, [auth, refresh]);

  return apiPrivate;
};

export default useAxiosPrivate;
