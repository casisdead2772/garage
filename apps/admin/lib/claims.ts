export type ClaimStatus = 'pending' | 'approved' | 'rejected' | 'cancelled';

export interface Claim {
  id: string;
  auto_service_point_id: string;
  point_name: string;
  requester_id: string;
  requester_phone: string;
  verification_method: 'company_phone' | 'document' | 'manual';
  status: ClaimStatus;
  requester_comment: string;
  decision_comment: string;
  reviewer_id: string;
  decided_at: string | null;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface ClaimList {
  items: Claim[];
  total: number;
}
