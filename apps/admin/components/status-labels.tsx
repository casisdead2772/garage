import {
  CLAIM_STATUS_LABELS,
  VERIFICATION_STATUS_LABELS,
  type ClaimStatus,
  type VerificationStatus,
} from '@/lib/auto-service-points';

export function ClaimStatusLabel({ status }: { status: ClaimStatus }) {
  return <span className={`status-pill status-pill--${status}`}>{CLAIM_STATUS_LABELS[status]}</span>;
}

export function VerificationStatusLabel({ status }: { status: VerificationStatus }) {
  return <span className={`status-pill status-pill--${status}`}>{VERIFICATION_STATUS_LABELS[status]}</span>;
}
