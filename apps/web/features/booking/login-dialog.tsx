"use client";

import LoginForm from "@/app/components/login-form";
import { Dialog } from "@/components/ui/dialog";

/** Signs in without leaving the page, so nothing entered is lost. */
export function LoginDialog({ open, phone, title, description, onOpenChange, onSuccess }: {
  open: boolean;
  phone?: string;
  title: string;
  description: string;
  onOpenChange: (open: boolean) => void;
  onSuccess: () => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange} title={title} description={description}>
      <LoginForm compact initialPhone={phone} onSuccess={onSuccess} />
    </Dialog>
  );
}
