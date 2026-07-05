import { forwardRef, type InputHTMLAttributes } from 'react';

interface FormInputProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
  error?: string;
}

const FormInput = forwardRef<HTMLInputElement, FormInputProps>(
  ({ label, error, id, className = '', ...rest }, ref) => {
    return (
      <div className="flex flex-col gap-1">
        <label htmlFor={id} className="text-sm text-muted">
          {label}
        </label>
        <input
          ref={ref}
          id={id}
          className={`rounded-md border bg-background px-3 py-2 text-sm text-white outline-none focus:border-primary ${
            error ? 'border-danger' : 'border-border'
          } ${className}`}
          {...rest}
        />
        {error && <span className="text-xs text-danger">{error}</span>}
      </div>
    );
  },
);

FormInput.displayName = 'FormInput';

export default FormInput;
