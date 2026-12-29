"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Field, Input } from "@/components/ui/field";
import { Select } from "@/components/ui/select";
import { Skeleton } from "@/components/ui/states";
import { appConfig } from "@/config/app";
import { pointPath, pointsKey, useCabinetRequest } from "@/features/cabinet/api";
import { CabinetPage } from "@/features/cabinet/cabinet-page";
import { errorText } from "@/lib/api-client";
import { MEMBERSHIP_ROLE_LABELS, serviceDisplayName, type ServiceInvitation, type ServiceMember, type ServiceProfilePoint } from "@/lib/service-cabinet";
import { fullPhone } from "@/lib/phone";

type Access = { members: ServiceMember[]; invitations: ServiceInvitation[] };

const ROLE_HELP = "Менеджер ведёт записи и меняет карточку. Сотрудник работает с записями. Доступом управляет только владелец.";
const LAST_OWNER = "Это единственный владелец. Сначала сделайте владельцем другого человека";
const ROLES = (["owner", "manager", "staff"] as const).map((value) => ({ value, label: MEMBERSHIP_ROLE_LABELS[value] }));

function LeaveButton({ point, userId }: { point: ServiceProfilePoint; userId: string }) {
  const request = useCabinetRequest();
  const client = useQueryClient();
  const router = useRouter();
  const leave = useMutation({
    mutationFn: () => request(`${pointPath(point.id)}/members/${userId}`, { method: "DELETE", messages: { 409: LAST_OWNER } }),
    onSuccess: async () => {
      toast.success("Вы больше не работаете с этим сервисом");
      router.replace("/cabinet");
      await client.invalidateQueries({ queryKey: pointsKey });
    },
    onError: (reason) => toast.error(errorText(reason)),
  });
  return (
    <ConfirmDialog
      trigger={<Button variant="danger" className="w-full sm:w-fit" loading={leave.isPending}>Выйти из сервиса</Button>}
      title="Выйти из сервиса?"
      description={`Вы потеряете доступ к «${serviceDisplayName(point)}». Вернуть его сможет только владелец.`}
      confirmLabel="Выйти"
      destructive
      onConfirm={() => leave.mutate()}
    />
  );
}

function OwnerAccess({ point }: { point: ServiceProfilePoint }) {
  const request = useCabinetRequest();
  const client = useQueryClient();
  const key = ["cabinet", "access", point.id];
  const base = pointPath(point.id);
  const access = useQuery({ queryKey: key, queryFn: () => request<Access>(`${base}/members`) });
  const [phone, setPhone] = useState<string>(appConfig.regional.phonePrefix);
  const [role, setRole] = useState("staff");
  const reload = () => client.invalidateQueries({ queryKey: key });

  const invite = useMutation({
    mutationFn: () => request<ServiceInvitation & { message_sent: boolean }>(`${base}/invitations`, {
      method: "POST",
      body: { phone: fullPhone(phone), role },
      messages: { 400: `Введите номер в международном формате, например ${appConfig.regional.phoneExample}`, 409: "У этого человека уже есть доступ или приглашение", 429: "Слишком много приглашений. Попробуйте завтра" },
    }),
    onSuccess: async () => {
      setPhone(appConfig.regional.phonePrefix);
      toast.success("Приглашение создано");
      await reload();
    },
  });
  const change = useMutation({
    mutationFn: ({ path, method, body }: { path: string; method: "PATCH" | "DELETE"; body?: { role: string } }) =>
      request(`${base}/${path}`, { method, body, messages: { 409: LAST_OWNER } }),
    onSuccess: async () => {
      toast.success("Доступ изменён");
      // The owner may have changed their own role.
      await Promise.all([reload(), client.invalidateQueries({ queryKey: pointsKey })]);
    },
    onError: async (reason) => {
      toast.error(errorText(reason));
      await reload();
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    invite.mutate();
  }

  return (
    <>
      <Card>
        <SectionHeader title="Пригласить" description={ROLE_HELP} />
        <form className="mt-5 grid items-end gap-3 sm:grid-cols-[1fr_1fr_auto]" onSubmit={submit}>
          <Field label="Номер телефона"><Input type="tel" value={phone} onChange={(event) => setPhone(event.target.value)} required /></Field>
          <Field label="Роль"><Select value={role} onValueChange={setRole} options={ROLES.filter(({ value }) => value !== "owner")} /></Field>
          <Button type="submit" loading={invite.isPending}>Пригласить</Button>
        </form>
        <p className="mt-3 text-sm leading-6 text-muted">Мы отправим приглашение сообщением. Если оно не пришло, попросите человека войти на сайт по этому номеру и открыть «Мои сервисы».</p>
        {invite.data && !invite.data.message_sent && (
          <Alert tone="warning" className="mt-3" title="Сообщение не отправлено">
            Приглашение для {invite.data.phone} действует, но лимит сообщений исчерпан. Попросите человека войти на сайт по этому номеру и открыть «Мои сервисы».
          </Alert>
        )}
        {invite.isError && <Alert className="mt-3">{errorText(invite.error)}</Alert>}
      </Card>

      <Card>
        <SectionHeader title="Кто имеет доступ" />
        {access.isPending && <Skeleton className="mt-5 h-24" />}
        {access.isError && <Alert className="mt-5" action={<Button size="sm" variant="secondary" className="min-h-11" onClick={() => void access.refetch()}>Повторить</Button>}>{errorText(access.error)}</Alert>}
        <ul className="mt-5 grid gap-2">
          {access.data?.members.map((member) => (
            <li className="grid items-center gap-3 rounded-xl border border-line p-4 sm:grid-cols-[1fr_12rem_6rem]" key={member.user_id}>
              <div className="min-w-0 break-words">
                <p className="font-semibold">{member.display_name || member.phone}{member.is_you && <span className="font-normal text-muted"> (вы)</span>}</p>
                {member.display_name && <p className="text-sm text-muted">{member.phone}</p>}
              </div>
              <Select
                aria-label={`Роль: ${member.phone}`}
                value={member.role}
                disabled={change.isPending}
                onValueChange={(next) => { if (next !== member.role) change.mutate({ path: `members/${member.user_id}`, method: "PATCH", body: { role: next } }); }}
                options={ROLES}
              />
              {!member.is_you && (
                <ConfirmDialog
                  trigger={<Button variant="ghost" disabled={change.isPending}>Убрать</Button>}
                  title="Убрать доступ?"
                  description={`${member.phone} сразу потеряет доступ к сервису.`}
                  confirmLabel="Убрать"
                  destructive
                  onConfirm={() => change.mutate({ path: `members/${member.user_id}`, method: "DELETE" })}
                />
              )}
            </li>
          ))}
          {access.data?.invitations.map((invitation) => (
            <li className="flex flex-wrap items-center gap-3 rounded-xl border border-dashed border-line p-4" key={invitation.id}>
              <span className="font-semibold">{invitation.phone}</span>
              <span className="text-sm text-muted">{MEMBERSHIP_ROLE_LABELS[invitation.role]}</span>
              <Badge tone="warning">Ждём входа</Badge>
              <Button className="ml-auto" variant="ghost" disabled={change.isPending} onClick={() => change.mutate({ path: `invitations/${invitation.id}`, method: "DELETE" })}>Отменить</Button>
            </li>
          ))}
        </ul>
      </Card>
    </>
  );
}

export function AccessPage({ pointId, userId }: { pointId: string; userId: string }) {
  return (
    <CabinetPage pointId={pointId} title="Доступ" description="Кто может работать с сервисом.">
      {(point) => point.membership_role === "owner" ? <OwnerAccess point={point} /> : (
        <Card className="grid gap-5">
          <p className="text-sm leading-6">Ваша роль: <strong>{MEMBERSHIP_ROLE_LABELS[point.membership_role]}</strong>. {ROLE_HELP}</p>
          <LeaveButton point={point} userId={userId} />
        </Card>
      )}
    </CabinetPage>
  );
}
