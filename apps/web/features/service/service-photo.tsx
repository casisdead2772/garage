"use client";

import Image from "next/image";
import { useState } from "react";

/** Wide service photo. Takes no space when the picture fails to load. */
export function ServicePhoto({ src, name }: { src: string; name: string }) {
  const [failed, setFailed] = useState(false);
  if (failed) return null;
  return (
    <div className="relative aspect-[16/9] overflow-hidden rounded-2xl bg-line lg:aspect-[2/1]">
      <Image
        className="object-cover"
        src={src}
        fill
        sizes="(min-width: 1024px) 860px, 100vw"
        unoptimized={!src.startsWith("/")}
        loading="eager"
        fetchPriority="high"
        alt={`Фото: ${name}`}
        onError={() => setFailed(true)}
      />
    </div>
  );
}
