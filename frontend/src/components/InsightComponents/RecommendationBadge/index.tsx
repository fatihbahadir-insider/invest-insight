import type { Recommendation } from '../../../services/market';

interface RecommendationBadgeProps {
  recommendation: Recommendation;
}

const styles: Record<Recommendation, string> = {
  buy: 'bg-success/15 text-success border-success/30',
  hold: 'bg-yellow-400/15 text-yellow-400 border-yellow-400/30',
  sell: 'bg-danger/15 text-danger border-danger/30',
};

const labels: Record<Recommendation, string> = {
  buy: 'Buy',
  hold: 'Hold',
  sell: 'Sell',
};

const RecommendationBadge = ({ recommendation }: RecommendationBadgeProps) => (
  <span
    className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${styles[recommendation]}`}
  >
    {labels[recommendation]}
  </span>
);

export default RecommendationBadge;
