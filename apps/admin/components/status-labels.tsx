import { Badge, type BadgeTone } from '@/components/ui/badge';
import {
  CLAIM_STATUS_LABELS,
  VERIFICATION_STATUS_LABELS,
  type ClaimStatus,
  type VerificationStatus,
} from '@/lib/auto-service-points';
import { CLAIM_REQUEST_STATUS_LABELS, type ClaimStatus as ClaimRequestStatus } from '@/lib/claims';
import { TAG_REQUEST_STATUS_LABELS, type TagRequestStatus } from '@/lib/tag-requests';

const TONES: Record<ClaimStatus | VerificationStatus | ClaimRequestStatus | TagRequestStatus, BadgeTone> = {
  pending: 'warning',
  approved: 'success',
  verified: 'success',
  claimed: 'success',
  rejected: 'danger',
  cancelled: 'neutral',
  unclaimed: 'neutral',
  unverified: 'neutral',
};

export function ClaimStatusLabel({ status }: { status: ClaimStatus }) {
  return <Badge tone={TONES[status]}>{CLAIM_STATUS_LABELS[status]}</Badge>;
}

export function VerificationStatusLabel({ status }: { status: VerificationStatus }) {
  return <Badge tone={TONES[status]}>{VERIFICATION_STATUS_LABELS[status]}</Badge>;
}

export function ClaimRequestStatusLabel({ status }: { status: ClaimRequestStatus }) {
  return <Badge tone={TONES[status]}>{CLAIM_REQUEST_STATUS_LABELS[status]}</Badge>;
}

export function TagRequestStatusLabel({ status }: { status: TagRequestStatus }) {
  return <Badge tone={TONES[status]}>{TAG_REQUEST_STATUS_LABELS[status]}</Badge>;
}
