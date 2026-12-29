import type { AutoServicePointCategory, OpeningHoursRule } from "./auto-service-points";
import type { WorkLevel } from "./service-offers";

export type MembershipRole = "owner" | "manager" | "staff";

export type ServiceProfilePoint = {
  id: string;
  name: string;
  name_ru: string | null;
  category: AutoServicePointCategory;
  phone: string | null;
  website: string | null;
  opening_hours: string | null;
  opening_hours_rules: OpeningHoursRule[];
  description: string | null;
  image_url: string | null;
  address: string | null;
  city: string;
  latitude: number;
  longitude: number;
  time_zone: string;
  price_category: "economy" | "medium" | "premium" | null;
  booking_mode: "none" | "slots" | "request" | "both";
  claim_status: "unclaimed" | "pending" | "claimed";
  verification_status: "unverified" | "verified" | "rejected";
  is_active: boolean;
  quality_flags: string[];
  membership_role: MembershipRole;
  created_at: string;
  updated_at: string;
};

export type ServicePointListResponse = {
  items: ServiceProfilePoint[];
};

export type CabinetSpecializationTag = {
  id: string;
  kind: "specialization" | "vehicle_make" | "feature" | "amenity";
  slug: string;
  name_ru: string;
  level?: WorkLevel | null;
  is_active: boolean;
};

export type CabinetSpecializationTagListResponse = {
  items: CabinetSpecializationTag[];
};

export type ServicePointTag = {
  tag: CabinetSpecializationTag;
  status: "pending" | "verified" | "rejected";
  requested_by: string | null;
  evidence: {
    url?: string;
    comment?: string;
  };
  verified_by: string | null;
  verified_at: string | null;
  rejection_reason: string;
  created_at: string;
};

export type ServicePointTagListResponse = {
  items: ServicePointTag[];
};

export const MEMBERSHIP_ROLE_LABELS: Record<MembershipRole, string> = {
  owner: "Владелец",
  manager: "Менеджер",
  staff: "Сотрудник",
};

/** The card has no exact place yet: the city centre was used when it was created. */
export function hasApproximateLocation(point: Pick<ServiceProfilePoint, "quality_flags">): boolean {
  return point.quality_flags.includes("approximate_location");
}

export function canEditCard(point: Pick<ServiceProfilePoint, "membership_role">): boolean {
  return point.membership_role !== "staff";
}

export type ClaimablePhone = { id: string; masked: string; label: string };

export type ClaimablePoint = {
  id: string;
  name: string;
  category: AutoServicePointCategory;
  address: string;
  city: string;
  phones: ClaimablePhone[];
  ownership: "free" | "owned" | "yours";
};

export type AppealStatus = "sent" | "under_review" | "approved" | "declined";

export type OwnAppeal = {
  id: string;
  point_id: string;
  point_name: string;
  status: AppealStatus;
  owner_deadline: string | null;
  decision_comment: string;
  decided_at: string | null;
  created_at: string;
};

/** What the current owner sees about an appeal: no contacts or documents of the applicant. */
export type OwnerAppeal = Pick<OwnAppeal, "id" | "status" | "owner_deadline" | "created_at"> & { owner_response: string };

export type ServiceMember = {
  user_id: string;
  phone: string;
  display_name: string;
  role: MembershipRole;
  is_you: boolean;
  created_at: string;
};

export type ServiceInvitation = { id: string; phone: string; role: MembershipRole; created_at: string };

export const TAG_STATUS_LABELS: Record<ServicePointTag["status"], string> = {
  verified: "Подтверждена",
  pending: "На проверке",
  rejected: "Отклонена",
};

export function serviceDisplayName(point: Pick<ServiceProfilePoint, "name" | "name_ru">): string {
  return point.name_ru || point.name;
}
