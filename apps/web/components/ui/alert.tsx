import { CircleAlert, CircleCheck, Info, TriangleAlert } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

const tones = {
  error: { box: "border-danger/20 bg-danger-soft text-danger", icon: CircleAlert },
  warning: { box: "border-warning/25 bg-warning-soft text-warning", icon: TriangleAlert },
  success: { box: "border-success/20 bg-success-soft text-success", icon: CircleCheck },
  info: { box: "border-line bg-canvas text-ink", icon: Info },
} as const;

export function Alert({ tone = "error", title, action, className, children }: {
  tone?: keyof typeof tones;
  title?: ReactNode;
  action?: ReactNode;
  className?: string;
  children?: ReactNode;
}) {
  const { box, icon: Icon } = tones[tone];
  return (
    <div className={cn("flex items-start gap-3 rounded-xl border px-4 py-3 text-sm leading-6", box, className)} role={tone === "error" ? "alert" : "status"}>
      <Icon className="mt-0.5 size-5 shrink-0" aria-hidden="true" />
      <div className="min-w-0 flex-1 break-words">
        {title && <p className="font-semibold">{title}</p>}
        {children}
        {action && <div className="mt-2">{action}</div>}
      </div>
    </div>
  );
}
