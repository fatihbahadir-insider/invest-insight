import { api } from '../services/api';
import type { ApiEnvelope, AuthResponseData } from '../services/types';
import useAuth from './useAuth';

const useRefreshToken = () => {
  const { setAuth } = useAuth();

  return async (): Promise<string> => {
    const response = await api.post<ApiEnvelope<AuthResponseData>>('/auth/refresh');
    const { accessToken, user } = response.data.data;
    setAuth({ accessToken, user });
    return accessToken;
  };
};

export default useRefreshToken;
