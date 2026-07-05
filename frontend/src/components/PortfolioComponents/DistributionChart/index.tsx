import { Cell, Legend, Pie, PieChart, ResponsiveContainer, Tooltip } from 'recharts';

import type { AssetTypeSummary } from '../../../services/portfolio';

const COLORS = ['#3b82f6', '#eab308', '#22c55e', '#a855f7', '#ef4444'];

const TYPE_LABELS: Record<string, string> = {
  crypto: 'Crypto',
  gold: 'Gold',
  silver: 'Silver',
  stock: 'Stocks',
};

const DistributionChart = ({ byType }: { byType: AssetTypeSummary[] }) => {
  const data = byType
    .map((entry) => ({ name: TYPE_LABELS[entry.type] ?? entry.type, value: Number(entry.totalValue) }))
    .filter((entry) => entry.value > 0);

  if (data.length === 0) {
    return (
      <div className="flex h-64 items-center justify-center rounded-lg border border-border bg-surface text-sm text-muted">
        No holdings to visualize yet.
      </div>
    );
  }

  return (
    <div className="h-64 rounded-lg border border-border bg-surface p-4">
      <ResponsiveContainer width="100%" height="100%">
        <PieChart>
          <Pie data={data} dataKey="value" nameKey="name" innerRadius={50} outerRadius={80} paddingAngle={2}>
            {data.map((entry, index) => (
              <Cell key={entry.name} fill={COLORS[index % COLORS.length]} />
            ))}
          </Pie>
          <Legend />
          <Tooltip
            formatter={(value) =>
              typeof value === 'number' ? value.toLocaleString(undefined, { maximumFractionDigits: 2 }) : value
            }
            contentStyle={{ backgroundColor: '#171a21', border: '1px solid #262b36', borderRadius: 8 }}
          />
        </PieChart>
      </ResponsiveContainer>
    </div>
  );
};

export default DistributionChart;
