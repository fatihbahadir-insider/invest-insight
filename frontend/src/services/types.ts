import axios from 'axios';

import type { AuthUser } from '../context/AuthProvider/context';

export interface ApiErrorBody {
  code: string;
  message: string;
}

export interface ApiEnvelope<T> {
  success: boolean;
  data: T;
  error: ApiErrorBody | null;
}

export interface AuthResponseData {
  accessToken: string;
  user: AuthUser;
}

export const getErrorMessage = (err: unknown, fallback = 'Something went wrong'): string => {
  if (axios.isAxiosError<ApiEnvelope<null>>(err)) {
    return err.response?.data?.error?.message ?? fallback;
  }
  return fallback;
};
