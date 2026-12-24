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

export const TAG_STATUS_LABELS: Record<ServicePointTag["status"], string> = {
  verified: "✓ Подтверждена",
  pending: "◷ На проверке",
  rejected: "× Отклонена",
};

export function serviceDisplayName(point: Pick<ServiceProfilePoint, "name" | "name_ru">): string {
  return point.name_ru || point.name;
}
