import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import toast from 'react-hot-toast';

import AuthInput from '../../components/AuthComponents/AuthInput';
import Button from '../../components/CommonComponents/Button';
import { api } from '../../services/api';
import { getErrorMessage, type ApiEnvelope, type AuthResponseData } from '../../services/types';
import useAuth from '../../hooks/useAuth';

const EMAIL_PATTERN = /^\S+@\S+\.\S+$/;
const MIN_PASSWORD_LENGTH = 8;

interface FormErrors {
  email?: string;
  password?: string;
  firstName?: string;
  lastName?: string;
}

const Register = () => {
  const { setAuth } = useAuth();
  const navigate = useNavigate();

  const emailRef = useRef<HTMLInputElement>(null);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [firstName, setFirstName] = useState('');
  const [lastName, setLastName] = useState('');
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
    } else if (password.length < MIN_PASSWORD_LENGTH) {
      next.password = `Password must be at least ${MIN_PASSWORD_LENGTH} characters`;
    }
    if (!firstName) {
      next.firstName = 'First name is required';
    }
    if (!lastName) {
      next.lastName = 'Last name is required';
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
      const response = await api.post<ApiEnvelope<AuthResponseData>>('/auth/register', {
        email,
        password,
        firstName,
        lastName,
      });
      setAuth(response.data.data);
      navigate('/', { replace: true });
    } catch (err) {
      toast.error(getErrorMessage(err, 'Registration failed'));
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div>
      <h1 className="mb-6 text-xl font-semibold">Register</h1>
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
          autoComplete="new-password"
          value={password}
          error={errors.password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <AuthInput
          id="firstName"
          type="text"
          label="First name"
          autoComplete="given-name"
          value={firstName}
          error={errors.firstName}
          onChange={(e) => setFirstName(e.target.value)}
        />
        <AuthInput
          id="lastName"
          type="text"
          label="Last name"
          autoComplete="family-name"
          value={lastName}
          error={errors.lastName}
          onChange={(e) => setLastName(e.target.value)}
        />
        <Button type="submit" isLoading={isSubmitting}>
          Register
        </Button>
      </form>
      <p className="mt-4 text-sm text-muted">
        Already have an account?{' '}
        <Link to="/login" className="text-primary">
          Login
        </Link>
      </p>
    </div>
  );
};

export default Register;
