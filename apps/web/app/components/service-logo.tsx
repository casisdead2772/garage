"use client";

import Image from "next/image";
import { useState } from "react";
import { CATEGORY_ICONS } from "@/features/catalog/categories";
import type { AutoServicePointCategory } from "@/lib/auto-service-points";

/** Square service picture. Falls back to the category icon when there is no picture or it fails to load. */
export default function ServiceLogo({ name, imageUrl, category }: {
  name: string;
  imageUrl: string | null;
  category: AutoServicePointCategory;
}) {
  const [failedUrl, setFailedUrl] = useState<string | null>(null);
  const Icon = CATEGORY_ICONS[category];

  return (
    <div className="grid size-16 shrink-0 place-items-center overflow-hidden rounded-xl bg-brand-soft text-brand sm:size-28 sm:rounded-2xl">
      {imageUrl && imageUrl !== failedUrl ? (
        <Image
          className="size-full object-cover"
          src={imageUrl}
          width={112}
          height={112}
          // Pictures may come from any host, so external ones bypass the optimizer.
          unoptimized={!imageUrl.startsWith("/")}
          alt={`Фото: ${name}`}
          onError={() => setFailedUrl(imageUrl)}
        />
      ) : (
        <Icon className="size-7 sm:size-10" strokeWidth={1.6} aria-hidden="true" />
      )}
    </div>
  );
}
