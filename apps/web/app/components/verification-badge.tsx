export default function VerificationBadge() {
  return (
    <span className="inline-flex min-h-6 w-fit items-center gap-1 whitespace-nowrap rounded-full border border-success/20 bg-success-soft px-2.5 py-1 text-[11px] font-bold leading-none text-success">
      <svg className="h-3.5 w-3.5" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="m3 8 3 3 7-7" />
      </svg>
      Проверено
    </span>
  );
}
