import type { HoldingResponse } from '../../../services/portfolio';

interface HoldingsTableProps {
  holdings: HoldingResponse[];
  onEdit: (holding: HoldingResponse) => void;
  onDelete: (holding: HoldingResponse) => void;
}

const formatNumber = (value: string | null) => {
  if (value === null) return '—';
  return Number(value).toLocaleString(undefined, { maximumFractionDigits: 2 });
};

const HoldingsTable = ({ holdings, onEdit, onDelete }: HoldingsTableProps) => {
  if (holdings.length === 0) {
    return (
      <div className="rounded-lg border border-border bg-surface p-8 text-center text-sm text-muted">
        No holdings yet. Add your first one to start tracking your portfolio.
      </div>
    );
  }

  return (
    <div className="overflow-x-auto rounded-lg border border-border bg-surface">
      <table className="w-full text-left text-sm">
        <thead>
          <tr className="border-b border-border text-xs uppercase text-muted">
            <th className="px-4 py-3 font-medium">Asset</th>
            <th className="px-4 py-3 font-medium">Amount</th>
            <th className="px-4 py-3 font-medium">Avg Buy Price</th>
            <th className="px-4 py-3 font-medium">Current Value</th>
            <th className="px-4 py-3 font-medium">P/L</th>
            <th className="px-4 py-3" />
          </tr>
        </thead>
        <tbody>
          {holdings.map((holding) => {
            const isProfit = holding.profitLoss !== null && Number(holding.profitLoss) >= 0;
            return (
              <tr key={holding.id} className="border-b border-border last:border-0">
                <td className="px-4 py-3">
                  <p className="font-medium text-white">{holding.assetName}</p>
                  <p className="text-xs text-muted">{holding.assetSymbol}</p>
                </td>
                <td className="px-4 py-3 text-white">
                  {formatNumber(holding.amount)} {holding.unit}
                </td>
                <td className="px-4 py-3 text-white">{formatNumber(holding.avgBuyPrice)}</td>
                <td className="px-4 py-3 text-white">{formatNumber(holding.currentValue)}</td>
                <td className={`px-4 py-3 ${isProfit ? 'text-success' : 'text-danger'}`}>
                  {holding.profitLoss !== null
                    ? `${formatNumber(holding.profitLoss)} (${formatNumber(holding.profitLossPercent)}%)`
                    : '—'}
                </td>
                <td className="px-4 py-3 text-right whitespace-nowrap">
                  <button
                    type="button"
                    onClick={() => onEdit(holding)}
                    className="mr-3 text-primary hover:underline"
                  >
                    Edit
                  </button>
                  <button type="button" onClick={() => onDelete(holding)} className="text-danger hover:underline">
                    Delete
                  </button>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};

export default HoldingsTable;
