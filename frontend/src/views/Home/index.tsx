import { useEffect, useState } from 'react';
import toast from 'react-hot-toast';

import LoadingState from '../../components/CommonComponents/LoadingState';
import PriceCard from '../../components/DashboardComponents/PriceCard';
import useAxiosPrivate from '../../hooks/useAxiosPrivate';
import { getAssets, getPrices, type AssetResponse, type PriceResponse } from '../../services/market';
import { getErrorMessage } from '../../services/types';

const Home = () => {
  const axiosPrivate = useAxiosPrivate();
  const [assets, setAssets] = useState<AssetResponse[]>([]);
  const [prices, setPrices] = useState<Record<string, PriceResponse>>({});
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    let isMounted = true;

    const load = async () => {
      try {
        const fetchedAssets = await getAssets(axiosPrivate);
        if (!isMounted) return;
        setAssets(fetchedAssets);

        const fetchedPrices = await getPrices(
          axiosPrivate,
          fetchedAssets.map((asset) => asset.symbol),
        );
        if (!isMounted) return;
        setPrices(Object.fromEntries(fetchedPrices.map((price) => [price.symbol, price])));
      } catch (err) {
        if (isMounted) toast.error(getErrorMessage(err, 'Failed to load market overview'));
      } finally {
        if (isMounted) setIsLoading(false);
      }
    };

    void load();

    return () => {
      isMounted = false;
    };
  }, [axiosPrivate]);

  if (isLoading) {
    return <LoadingState label="Loading market overview…" />;
  }

  return (
    <div>
      <h1 className="mb-6 text-xl font-semibold">Market Overview</h1>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {assets.map((asset) => (
          <PriceCard key={asset.id} asset={asset} price={prices[asset.symbol]} />
        ))}
      </div>
    </div>
  );
};

export default Home;
