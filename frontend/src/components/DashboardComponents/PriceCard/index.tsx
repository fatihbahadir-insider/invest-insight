import type { AssetResponse, PriceResponse } from '../../../services/market';

interface PriceCardProps {
  asset: AssetResponse;
  price?: PriceResponse;
}

const PriceCard = ({ asset, price }: PriceCardProps) => (
  <div className="rounded-lg border border-border bg-surface p-4">
    <p className="font-semibold text-white">{asset.name}</p>
    <p className="text-xs text-muted">{asset.symbol}</p>
    <p className="mt-3 text-lg font-semibold text-white">
      {price ? Number(price.price).toLocaleString(undefined, { maximumFractionDigits: 2 }) : '—'}
    </p>
    <p className="text-xs text-muted">per {asset.unit}</p>
  </div>
);

export default PriceCard;
