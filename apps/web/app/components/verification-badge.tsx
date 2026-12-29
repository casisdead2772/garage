import { Check } from "lucide-react";
import { Badge } from "@/components/ui/badge";

export default function VerificationBadge() {
  return <Badge tone="success"><Check strokeWidth={3} aria-hidden="true" />Проверено</Badge>;
}
