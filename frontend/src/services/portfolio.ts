import type { AxiosInstance } from 'axios';

import type { AssetType } from './market';
import type { ApiEnvelope } from './types';

export interface HoldingResponse {
  id: number;
  assetId: number;
  assetSymbol: string;
  assetName: string;
  assetType: AssetType;
  unit: 'gram' | 'piece' | 'lot';
  amount: string;
  avgBuyPrice: string;
  currency: string;
  currentPrice: string | null;
  currentValue: string | null;
  profitLoss: string | null;
  profitLossPercent: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface CreateHoldingRequest {
  assetId: number;
  amount: string;
  avgBuyPrice: string;
  currency: string;
}

export type UpdateHoldingRequest = Omit<CreateHoldingRequest, 'assetId'>;

export interface AssetTypeSummary {
  type: AssetType;
  totalCost: string;
  totalValue: string;
  profitLoss: string;
  profitLossPercent: string;
}

export interface PortfolioSummaryResponse {
  totalCost: string;
  totalValue: string;
  profitLoss: string;
  profitLossPercent: string;
  byType: AssetTypeSummary[];
}

export const getHoldings = async (axios: AxiosInstance): Promise<HoldingResponse[]> => {
  const response = await axios.get<ApiEnvelope<HoldingResponse[]>>('/holdings');
  return response.data.data;
};

export const createHolding = async (
  axios: AxiosInstance,
  payload: CreateHoldingRequest,
): Promise<HoldingResponse> => {
  const response = await axios.post<ApiEnvelope<HoldingResponse>>('/holdings', payload);
  return response.data.data;
};

export const updateHolding = async (
  axios: AxiosInstance,
  id: number,
  payload: UpdateHoldingRequest,
): Promise<HoldingResponse> => {
  const response = await axios.put<ApiEnvelope<HoldingResponse>>(`/holdings/${id}`, payload);
  return response.data.data;
};

export const deleteHolding = async (axios: AxiosInstance, id: number): Promise<void> => {
  await axios.delete(`/holdings/${id}`);
};

export const getSummary = async (axios: AxiosInstance): Promise<PortfolioSummaryResponse> => {
  const response = await axios.get<ApiEnvelope<PortfolioSummaryResponse>>('/portfolio/summary');
  return response.data.data;
};
