import type { AxiosInstance } from 'axios';

import type { ApiEnvelope } from './types';

export type AssetType = 'crypto' | 'gold' | 'silver' | 'stock';
export type Recommendation = 'buy' | 'hold' | 'sell';

export interface AssetResponse {
  id: number;
  type: AssetType;
  symbol: string;
  name: string;
  unit: 'gram' | 'piece' | 'lot';
}

export interface InsightResponse {
  id: number;
  assetId: number;
  assetSymbol: string;
  assetName: string;
  recommendation: Recommendation;
  rationale: string;
  confidence: number;
  createdAt: string;
}

export interface PriceResponse {
  symbol: string;
  price: string;
  updatedAt: string;
}

export const getAssets = async (axios: AxiosInstance, type?: AssetType): Promise<AssetResponse[]> => {
  const response = await axios.get<ApiEnvelope<AssetResponse[]>>('/assets', {
    params: type ? { type } : undefined,
  });
  return response.data.data;
};

export const getInsights = async (axios: AxiosInstance, type: AssetType): Promise<InsightResponse[]> => {
  const response = await axios.get<ApiEnvelope<InsightResponse[]>>('/insights', { params: { type } });
  return response.data.data;
};

export const getPrices = async (axios: AxiosInstance, symbols: string[]): Promise<PriceResponse[]> => {
  const response = await axios.get<ApiEnvelope<PriceResponse[]>>('/prices', {
    params: { symbols: symbols.join(',') },
  });
  return response.data.data;
};
