export type AppealStatus = 'sent' | 'under_review' | 'approved' | 'declined';
export type AppealTab = 'open' | 'approved' | 'declined';

export const APPEAL_STATUS_LABELS: Record<AppealStatus, string> = {
  sent: 'Новое',
  under_review: 'На рассмотрении',
  approved: 'Сервис передан',
  declined: 'Отклонено',
};

interface AppealEvent {
  event: string;
  actor: string;
  role: string;
  comment: string;
  created_at: string;
}

export interface Appeal {
  id: string;
  point_id: string;
  point_name: string;
  point_address: string;
  status: AppealStatus;
  applicant_phone: string;
  position: string;
  comment: string;
  owner_phones: string[];
  owner_deadline: string | null;
  owner_response: string;
  owner_responded_at: string | null;
  can_approve: boolean;
  decision_comment: string;
  decided_at: string | null;
  version: number;
  created_at: string;
  documents: { id: string; name: string; content_type: string; size_bytes: number }[];
  history: AppealEvent[];
  access_history: AppealEvent[];
}
