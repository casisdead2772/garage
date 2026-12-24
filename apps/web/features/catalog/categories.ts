import { CircleDot, ClipboardCheck, Droplets, Sparkles, Wrench, type LucideIcon } from "lucide-react";
import type { AutoServicePointCategory } from "@/lib/auto-service-points";

export const CATEGORY_ICONS: Record<AutoServicePointCategory, LucideIcon> = {
  car_repair: Wrench,
  car_wash: Droplets,
  tyres: CircleDot,
  vehicle_inspection: ClipboardCheck,
  car_detailing: Sparkles,
};
