import { Share2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import type { SectionProps } from "./editor";

export function HistoryForSale({ vehicle, onEdit }: SectionProps) {
  return (
    <Card>
      <SectionHeader
        as="h3"
        className="[&_h3]:text-xl"
        title="История для продажи"
        description="Покупатель откроет список работ по ссылке или сохранит его в PDF. Номер, VIN, цены и заметки скрыты, пока вы сами их не включите."
        action={<Button size="sm" variant="secondary" onClick={() => onEdit({ kind: "share", vehicle })}><Share2 className="size-4" aria-hidden="true" />Поделиться историей</Button>}
      />
    </Card>
  );
}
