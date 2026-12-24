import type { GarageDocument, GarageDocumentKind } from "@/lib/garage";

export const DOCUMENT_KINDS: Record<GarageDocumentKind, string> = {
  insurance: "Страховка",
  inspection: "Техосмотр",
  registration: "Регистрация",
  other: "Другой документ",
};

export function documentName(document: GarageDocument): string {
  return document.title || DOCUMENT_KINDS[document.kind];
}
