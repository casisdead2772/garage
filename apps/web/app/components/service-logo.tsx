import Image from "next/image";
import { appConfig } from "../../config/app";

function initials(name: string): string {
  const words = name.replace(/[«»"]/g, "").split(/\s+/).filter(Boolean);
  const significant = words.filter((word) => word.length > 3);
  return (significant.length > 0 ? significant : words)
    .slice(0, 2)
    .map((word) => word[0]?.toLocaleUpperCase(appConfig.regional.locale) ?? "")
    .join("") || "P";
}

export default function ServiceLogo({
  name,
  imageUrl,
  compact = false,
}: {
  name: string;
  imageUrl: string;
  compact?: boolean;
}) {
  const className = compact ? "service-logo service-logo--compact" : "service-logo";
  const alt = `Логотип: ${name}`;

  if (imageUrl.startsWith("/")) {
    return (
      <div className={className}>
        <Image src={imageUrl} width={160} height={160} alt={alt} />
      </div>
    );
  }

  if (imageUrl) {
    return (
      <div className={className}>
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src={imageUrl} width={160} height={160} loading="lazy" alt={alt} />
      </div>
    );
  }

  return (
    <div className={className} role="img" aria-label={alt}>
      <span className="service-logo__fallback" aria-hidden="true">{initials(name)}</span>
    </div>
  );
}
