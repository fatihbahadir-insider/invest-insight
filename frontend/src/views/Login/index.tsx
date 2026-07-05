import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import toast from 'react-hot-toast';

import AuthInput from '../../components/AuthComponents/AuthInput';
import Button from '../../components/CommonComponents/Button';
import { api } from '../../services/api';
import { getErrorMessage, type ApiEnvelope, type AuthResponseData } from '../../services/types';
import useAuth from '../../hooks/useAuth';

const EMAIL_PATTERN = /^\S+@\S+\.\S+$/;

interface FormErrors {
  email?: string;
  password?: string;
}

const Login = () => {
  const { setAuth } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const from = (location.state as { from?: Location })?.from?.pathname ?? '/';

  const emailRef = useRef<HTMLInputElement>(null);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<FormErrors>({});
  const [isSubmitting, setIsSubmitting] = useState(false);

  useEffect(() => {
    emailRef.current?.focus();
  }, []);

  const validate = (): FormErrors => {
    const next: FormErrors = {};
    if (!email) {
      next.email = 'Email is required';
    } else if (!EMAIL_PATTERN.test(email)) {
      next.email = 'Enter a valid email address';
    }
    if (!password) {
      next.password = 'Password is required';
    }
    return next;
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    const validationErrors = validate();
    setErrors(validationErrors);
    if (Object.keys(validationErrors).length > 0) {
      return;
    }

    setIsSubmitting(true);
    try {
      const response = await api.post<ApiEnvelope<AuthResponseData>>('/auth/login', { email, password });
      setAuth(response.data.data);
      navigate(from, { replace: true });
    } catch (err) {
      toast.error(getErrorMessage(err, 'Login failed'));
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div>
      <h1 className="mb-6 text-xl font-semibold">Login</h1>
      <form className="flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
        <AuthInput
          ref={emailRef}
          id="email"
          type="email"
          label="Email"
          autoComplete="email"
          value={email}
          error={errors.email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <AuthInput
          id="password"
          type="password"
          label="Password"
          autoComplete="current-password"
          value={password}
          error={errors.password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <Button type="submit" isLoading={isSubmitting}>
          Login
        </Button>
      </form>
      <p className="mt-4 text-sm text-muted">
        Don&apos;t have an account?{' '}
        <Link to="/register" className="text-primary">
          Register
        </Link>
      </p>
    </div>
  );
};

export default Login;
