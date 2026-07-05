import { createContext, type Dispatch, type SetStateAction } from 'react';

export interface AuthUser {
  id: number;
  email: string;
  firstName: string;
  lastName: string;
}

export interface AuthState {
  accessToken: string;
  user: AuthUser;
}

export interface AuthContextValue {
  auth: AuthState | null;
  setAuth: Dispatch<SetStateAction<AuthState | null>>;
}

export const AuthContext = createContext<AuthContextValue | undefined>(undefined);
