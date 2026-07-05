import type { PortfolioSummaryResponse } from '../../../services/portfolio';

const formatNumber = (value: string) => Number(value).toLocaleString(undefined, { maximumFractionDigits: 2 });

const SummaryCards = ({ summary }: { summary: PortfolioSummaryResponse }) => {
  const isProfit = Number(summary.profitLoss) >= 0;

  return (
    <div className="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
      <div className="rounded-lg border border-border bg-surface p-4">
        <p className="text-xs text-muted">Total Value</p>
        <p className="mt-1 text-xl font-semibold text-white">{formatNumber(summary.totalValue)}</p>
      </div>
      <div className="rounded-lg border border-border bg-surface p-4">
        <p className="text-xs text-muted">Total Cost</p>
        <p className="mt-1 text-xl font-semibold text-white">{formatNumber(summary.totalCost)}</p>
      </div>
      <div className="rounded-lg border border-border bg-surface p-4">
        <p className="text-xs text-muted">Profit / Loss</p>
        <p className={`mt-1 text-xl font-semibold ${isProfit ? 'text-success' : 'text-danger'}`}>
          {formatNumber(summary.profitLoss)} ({formatNumber(summary.profitLossPercent)}%)
        </p>
      </div>
    </div>
  );
};

export default SummaryCards;
