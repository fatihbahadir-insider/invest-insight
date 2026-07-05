import { useEffect, useState, type FormEvent } from 'react';
import toast from 'react-hot-toast';

import Button from '../../CommonComponents/Button';
import FormInput from '../../CommonComponents/FormInput';
import Modal from '../../CommonComponents/Modal';
import useAxiosPrivate from '../../../hooks/useAxiosPrivate';
import type { AssetResponse } from '../../../services/market';
import { createHolding, updateHolding, type HoldingResponse } from '../../../services/portfolio';
import { getErrorMessage } from '../../../services/types';

const CURRENCIES = ['USD', 'TRY'];

interface HoldingModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSaved: () => void;
  assets: AssetResponse[];
  holding: HoldingResponse | null;
}

interface FormErrors {
  assetId?: string;
  amount?: string;
  avgBuyPrice?: string;
}

const HoldingModal = ({ isOpen, onClose, onSaved, assets, holding }: HoldingModalProps) => {
  const axiosPrivate = useAxiosPrivate();
  const isEditMode = holding !== null;

  const [assetId, setAssetId] = useState('');
  const [amount, setAmount] = useState('');
  const [avgBuyPrice, setAvgBuyPrice] = useState('');
  const [currency, setCurrency] = useState('USD');
  const [errors, setErrors] = useState<FormErrors>({});
  const [isSubmitting, setIsSubmitting] = useState(false);

  useEffect(() => {
    if (!isOpen) return;

    if (holding) {
      setAssetId(String(holding.assetId));
      setAmount(holding.amount);
      setAvgBuyPrice(holding.avgBuyPrice);
      setCurrency(holding.currency);
    } else {
      setAssetId(assets[0] ? String(assets[0].id) : '');
      setAmount('');
      setAvgBuyPrice('');
      setCurrency('USD');
    }
    setErrors({});
  }, [isOpen, holding, assets]);

  const validate = (): FormErrors => {
    const next: FormErrors = {};
    if (!assetId) {
      next.assetId = 'Select an asset';
    }

    const amountNum = Number(amount);
    if (!amount || Number.isNaN(amountNum) || amountNum <= 0) {
      next.amount = 'Amount must be greater than zero';
    }

    const avgBuyPriceNum = Number(avgBuyPrice);
    if (!avgBuyPrice || Number.isNaN(avgBuyPriceNum) || avgBuyPriceNum < 0) {
      next.avgBuyPrice = 'Must be zero or greater';
    }

    return next;
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    const validationErrors = validate();
    setErrors(validationErrors);
    if (Object.keys(validationErrors).length > 0) {
      return;
    }

    setIsSubmitting(true);
    try {
      if (holding) {
        await updateHolding(axiosPrivate, holding.id, { amount, avgBuyPrice, currency });
      } else {
        await createHolding(axiosPrivate, { assetId: Number(assetId), amount, avgBuyPrice, currency });
      }
      onSaved();
      onClose();
    } catch (err) {
      toast.error(getErrorMessage(err, isEditMode ? 'Failed to update holding' : 'Failed to add holding'));
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title={isEditMode ? 'Edit Holding' : 'Add Holding'}>
      <form className="flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
        <div className="flex flex-col gap-1">
          <label htmlFor="assetId" className="text-sm text-muted">
            Asset
          </label>
          <select
            id="assetId"
            value={assetId}
            disabled={isEditMode}
            onChange={(e) => setAssetId(e.target.value)}
            className="rounded-md border border-border bg-background px-3 py-2 text-sm text-white outline-none focus:border-primary disabled:opacity-60"
          >
            {assets.map((asset) => (
              <option key={asset.id} value={asset.id}>
                {asset.name} ({asset.symbol})
              </option>
            ))}
          </select>
          {errors.assetId && <span className="text-xs text-danger">{errors.assetId}</span>}
        </div>

        <FormInput
          id="amount"
          type="number"
          step="any"
          label="Amount"
          value={amount}
          error={errors.amount}
          onChange={(e) => setAmount(e.target.value)}
        />
        <FormInput
          id="avgBuyPrice"
          type="number"
          step="any"
          label="Average Buy Price"
          value={avgBuyPrice}
          error={errors.avgBuyPrice}
          onChange={(e) => setAvgBuyPrice(e.target.value)}
        />

        <div className="flex flex-col gap-1">
          <label htmlFor="currency" className="text-sm text-muted">
            Currency
          </label>
          <select
            id="currency"
            value={currency}
            onChange={(e) => setCurrency(e.target.value)}
            className="rounded-md border border-border bg-background px-3 py-2 text-sm text-white outline-none focus:border-primary"
          >
            {CURRENCIES.map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </select>
        </div>

        <Button type="submit" isLoading={isSubmitting}>
          {isEditMode ? 'Save Changes' : 'Add Holding'}
        </Button>
      </form>
    </Modal>
  );
};

export default HoldingModal;
