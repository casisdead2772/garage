import { apiRequest } from "@/lib/api-client";

export type Notification = {
  id: string;
  kind: string;
  title: string;
  body: string;
  /** Path on this site, may be empty. */
  link: string;
  created_at: string;
  read_at: string | null;
};

export type NotificationPage = { items: Notification[]; next_cursor: string | null };

export type Preferences = {
  sms_changes: boolean;
  sms_reminders: boolean;
  quiet_enabled: boolean;
  quiet_from: string;
  quiet_to: string;
};

export type ServiceSettings = { new_bookings: boolean; changes: boolean; morning_list: boolean; sms: boolean };

export type ServiceNotificationsView = {
  telegram_configured: boolean;
  sms_available: boolean;
  /** The owner sees everybody, other members only themselves. */
  members: {
    user_id: string;
    name: string;
    role: "owner" | "manager" | "staff";
    is_you: boolean;
    telegram_connected: boolean;
    settings: ServiceSettings;
  }[];
};

export type TelegramLink = { url: string; expires_at: string };

export type PersonalTelegram = { configured: boolean; connected: boolean };

export const notificationKeys = {
  all: ["notifications"] as const,
  list: ["notifications", "list"] as const,
  unread: ["notifications", "unread"] as const,
  preferences: ["notification-preferences"] as const,
  telegram: ["notification-telegram"] as const,
  service: (pointId: string) => ["cabinet", "notifications", pointId] as const,
};

export const fetchUnread = () => apiRequest<{ count: number }>("/api/notifications/unread");
export const fetchNotifications = (cursor: string) =>
  apiRequest<NotificationPage>(`/api/notifications${cursor ? `?cursor=${encodeURIComponent(cursor)}` : ""}`);
/** `before` covers everything up to the newest shown item, so a message that arrives meanwhile stays unread. */
export const markRead = (body: { ids: string[] } | { before: string }) =>
  apiRequest<void>("/api/notifications/read", { method: "POST", body, keepalive: true });
export const fetchPreferences = () => apiRequest<Preferences>("/api/notifications/settings");
export const savePreferences = (body: Preferences) =>
  apiRequest<Preferences>("/api/notifications/settings", { method: "PUT", body });
