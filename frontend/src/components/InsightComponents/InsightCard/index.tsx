import type { InsightResponse } from '../../../services/market';
import RecommendationBadge from '../RecommendationBadge';

const InsightCard = ({ insight }: { insight: InsightResponse }) => (
  <div className="rounded-lg border border-border bg-surface p-4">
    <div className="mb-2 flex items-start justify-between gap-2">
      <div>
        <p className="font-semibold text-white">{insight.assetName}</p>
        <p className="text-xs text-muted">{insight.assetSymbol}</p>
      </div>
      <RecommendationBadge recommendation={insight.recommendation} />
    </div>
    <p className="mb-3 text-sm text-muted">{insight.rationale}</p>
    <div className="flex items-center gap-2">
      <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-background">
        <div className="h-full rounded-full bg-primary" style={{ width: `${insight.confidence}%` }} />
      </div>
      <span className="text-xs text-muted">{insight.confidence}%</span>
    </div>
  </div>
);

export default InsightCard;
