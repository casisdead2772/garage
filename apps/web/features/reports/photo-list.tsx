import { FileText } from "lucide-react";
import Image from "next/image";
import type { ReactNode } from "react";
import type { ReportPhoto } from "@/lib/reports";

/** Photos open in full in a new tab. */
export function PhotoList({ photos, url, children }: {
  photos: ReportPhoto[];
  url: (photoId: string) => string;
  /** Actions under a photo. */
  children?: (photo: ReportPhoto) => ReactNode;
}) {
  if (photos.length === 0) return null;
  return (
    <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
      {photos.map((photo) => (
        <li className="grid min-w-0 content-start gap-2" key={photo.id}>
          <a className="relative grid aspect-[4/3] place-items-center overflow-hidden rounded-xl border border-line bg-canvas text-muted" href={url(photo.id)} target="_blank" rel="noreferrer" aria-label={`Открыть: ${photo.name}`}>
            {photo.content_type === "application/pdf"
              ? <FileText className="size-8" aria-hidden="true" />
              // The file is private, so the browser loads it itself with the session cookie.
              : <Image className="object-cover" src={url(photo.id)} alt="" fill sizes="16rem" unoptimized />}
          </a>
          {children?.(photo)}
        </li>
      ))}
    </ul>
  );
}
