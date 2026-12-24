export type TagRequestStatus = 'pending' | 'verified' | 'rejected';

export interface TagRequestPoint {
  id: string;
  name: string;
  is_active: boolean;
}

export interface TagRequester {
  id: string;
  phone: string;
  display_name: string;
}

export interface TagRequestTag {
  id: string;
  kind: string;
  slug: string;
  name_ru: string;
  level?: 'basic' | 'specialized' | null;
  is_active: boolean;
}

export interface TagRequestEvidence {
  url: string;
  comment: string;
}

export interface TagRequest {
  point: TagRequestPoint;
  requester: TagRequester | null;
  tag: TagRequestTag;
  status: TagRequestStatus;
  evidence: TagRequestEvidence;
  verified_by: string | null;
  verified_at: string | null;
  rejection_reason: string;
  created_at: string;
}

export interface TagRequestList {
  items: TagRequest[];
  total: number;
}

export const TAG_REQUEST_STATUS_LABELS: Record<TagRequestStatus, string> = {
  pending: 'На проверке',
  verified: 'Подтверждена',
  rejected: 'Отклонена',
};
