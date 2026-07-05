const LoadingState = ({ label = 'Loading…' }: { label?: string }) => (
  <div className="flex items-center justify-center py-16 text-sm text-muted">{label}</div>
);

export default LoadingState;
