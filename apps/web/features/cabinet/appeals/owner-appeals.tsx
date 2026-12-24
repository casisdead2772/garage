"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Textarea } from "@/components/ui/field";
import { pointPath, useCabinetRequest } from "@/features/cabinet/api";
import { errorText } from "@/lib/api-client";
import type { OwnerAppeal } from "@/lib/service-cabinet";
import { formatMoment } from "./appeal-list";

function Question({ pointId, appeal }: { pointId: string; appeal: OwnerAppeal }) {
  const request = useCabinetRequest();
  const client = useQueryClient();
  const [comment, setComment] = useState("");
  const answer = useMutation({
    mutationFn: () => request(`${pointPath(pointId)}/appeals/${appeal.id}/response`, {
      method: "POST",
      body: { comment: comment.trim() },
      messages: { 400: "Напишите хотя бы несколько слов", 409: "Ответ уже отправлен или решение принято. Обновите страницу" },
    }),
    onSuccess: async () => {
      toast.success("Ответ отправлен администратору");
      await client.invalidateQueries({ queryKey: ["cabinet", "point-appeals", pointId] });
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    answer.mutate();
  }

  return (
    <Alert tone="warning" title="Другой человек говорит, что это его сервис">
      {appeal.owner_response ? (
        <p className="break-words">Вы ответили: «{appeal.owner_response}». Решение примет администратор, пока всё остаётся как есть.</p>
      ) : (
        <form className="mt-1 grid gap-3" onSubmit={submit}>
          <p>
            Объясните, почему сервисом управляете вы.
            {appeal.owner_deadline && ` Ответьте до ${formatMoment(appeal.owner_deadline)}: после этого администратор может решить без вас.`}
          </p>
          <Field label="Ваш ответ"><Textarea value={comment} onChange={(event) => setComment(event.target.value)} minLength={3} maxLength={2000} required /></Field>
          {answer.isError && <Alert>{errorText(answer.error)}</Alert>}
          <Button type="submit" className="w-full sm:w-fit" loading={answer.isPending}>Отправить ответ</Button>
        </form>
      )}
    </Alert>
  );
}

export function OwnerAppeals({ pointId }: { pointId: string }) {
  const request = useCabinetRequest();
  const appeals = useQuery({
    queryKey: ["cabinet", "point-appeals", pointId],
    queryFn: async () => (await request<{ items: OwnerAppeal[] }>(`${pointPath(pointId)}/appeals`)).items,
  });
  if (appeals.isError) return <Alert>Не удалось проверить обращения по сервису. {errorText(appeals.error)}</Alert>;
  return appeals.data?.map((appeal) => <Question pointId={pointId} appeal={appeal} key={appeal.id} />);
}
