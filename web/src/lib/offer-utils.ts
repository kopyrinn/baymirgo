import { Offer } from '@/types';

type OfferWithRequestRef = Offer & {
  request_id?: number | string;
  engineer_id?: number | string;
  request?: {
    id?: number | string;
  };
  engineer?: {
    id?: number | string;
  };
};

export function getOfferRequestId(offer: OfferWithRequestRef): string {
  const requestId = offer.requestId ?? offer.request_id ?? offer.request?.id;
  return requestId == null ? '' : String(requestId);
}

export function getOfferEngineerId(offer: OfferWithRequestRef): string {
  const engineerId = offer.engineerId ?? offer.engineer_id ?? offer.engineer?.id;
  return engineerId == null ? '' : String(engineerId);
}
