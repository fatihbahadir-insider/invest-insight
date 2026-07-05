import { useEffect, useState } from 'react';
import toast from 'react-hot-toast';

import LoadingState from '../../components/CommonComponents/LoadingState';
import InsightCard from '../../components/InsightComponents/InsightCard';
import useAxiosPrivate from '../../hooks/useAxiosPrivate';
import { getInsights, type InsightResponse } from '../../services/market';
import { getErrorMessage } from '../../services/types';

const Crypto = () => {
  const axiosPrivate = useAxiosPrivate();
  const [insights, setInsights] = useState<InsightResponse[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    let isMounted = true;

    const load = async () => {
      try {
        const fetched = await getInsights(axiosPrivate, 'crypto');
        if (isMounted) setInsights(fetched);
      } catch (err) {
        if (isMounted) toast.error(getErrorMessage(err, 'Failed to load crypto insights'));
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
    return <LoadingState label="Loading crypto insights…" />;
  }

  return (
    <div>
      <h1 className="mb-6 text-xl font-semibold">Crypto</h1>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {insights.map((insight) => (
          <InsightCard key={insight.id} insight={insight} />
        ))}
      </div>
    </div>
  );
};

export default Crypto;
