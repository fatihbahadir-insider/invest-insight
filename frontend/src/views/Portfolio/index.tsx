import { useCallback, useEffect, useState } from 'react';
import toast from 'react-hot-toast';

import LoadingState from '../../components/CommonComponents/LoadingState';
import DistributionChart from '../../components/PortfolioComponents/DistributionChart';
import HoldingModal from '../../components/PortfolioComponents/HoldingModal';
import HoldingsTable from '../../components/PortfolioComponents/HoldingsTable';
import SummaryCards from '../../components/PortfolioComponents/SummaryCards';
import useAxiosPrivate from '../../hooks/useAxiosPrivate';
import { getAssets, type AssetResponse } from '../../services/market';
import {
  deleteHolding,
  getHoldings,
  getSummary,
  type HoldingResponse,
  type PortfolioSummaryResponse,
} from '../../services/portfolio';
import { getErrorMessage } from '../../services/types';

const Portfolio = () => {
  const axiosPrivate = useAxiosPrivate();

  const [assets, setAssets] = useState<AssetResponse[]>([]);
  const [holdings, setHoldings] = useState<HoldingResponse[]>([]);
  const [summary, setSummary] = useState<PortfolioSummaryResponse | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  const [isModalOpen, setIsModalOpen] = useState(false);
  const [editingHolding, setEditingHolding] = useState<HoldingResponse | null>(null);

  const loadPortfolio = useCallback(async () => {
    const [fetchedHoldings, fetchedSummary] = await Promise.all([
      getHoldings(axiosPrivate),
      getSummary(axiosPrivate),
    ]);
    setHoldings(fetchedHoldings);
    setSummary(fetchedSummary);
  }, [axiosPrivate]);

  useEffect(() => {
    let isMounted = true;

    const load = async () => {
      try {
        const [fetchedAssets] = await Promise.all([getAssets(axiosPrivate), loadPortfolio()]);
        if (isMounted) setAssets(fetchedAssets);
      } catch (err) {
        if (isMounted) toast.error(getErrorMessage(err, 'Failed to load portfolio'));
      } finally {
        if (isMounted) setIsLoading(false);
      }
    };

    void load();

    return () => {
      isMounted = false;
    };
  }, [axiosPrivate, loadPortfolio]);

  const handleAdd = () => {
    setEditingHolding(null);
    setIsModalOpen(true);
  };

  const handleEdit = (holding: HoldingResponse) => {
    setEditingHolding(holding);
    setIsModalOpen(true);
  };

  const handleSaved = () => {
    void loadPortfolio().catch((err) => toast.error(getErrorMessage(err, 'Failed to refresh portfolio')));
  };

  const handleDelete = async (holding: HoldingResponse) => {
    if (!window.confirm(`Delete your ${holding.assetSymbol} holding?`)) {
      return;
    }
    try {
      await deleteHolding(axiosPrivate, holding.id);
      await loadPortfolio();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Failed to delete holding'));
    }
  };

  if (isLoading) {
    return <LoadingState label="Loading portfolio…" />;
  }

  return (
    <div>
      <div className="mb-6 flex items-center justify-between">
        <h1 className="text-xl font-semibold">Portfolio</h1>
        <button
          type="button"
          onClick={handleAdd}
          className="rounded-md bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-hover"
        >
          Add Holding
        </button>
      </div>

      {summary && (
        <>
          <SummaryCards summary={summary} />
          <div className="mb-6">
            <DistributionChart byType={summary.byType} />
          </div>
        </>
      )}

      <HoldingsTable holdings={holdings} onEdit={handleEdit} onDelete={(h) => void handleDelete(h)} />

      <HoldingModal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        onSaved={handleSaved}
        assets={assets}
        holding={editingHolding}
      />
    </div>
  );
};

export default Portfolio;
