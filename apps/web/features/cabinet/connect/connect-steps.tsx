import { cn } from "@/lib/cn";

const STEPS = [
  ["Войдите по номеру телефона", "Подойдёт ваш личный номер, пароль не нужен."],
  ["Найдите свой сервис", "По названию, телефону или адресу. Если его нет в каталоге, создайте новый: это одна короткая форма."],
  ["Откройте кабинет", "Для карточки из каталога нужен код, он придёт на телефон сервиса. Новый сервис откроется сразу, без кода."],
] as const;

/** How a service gets connected. A signed-in person has already done the first step. */
export function ConnectSteps({ signedIn = false, className }: { signedIn?: boolean; className?: string }) {
  const steps = signedIn ? STEPS.slice(1) : STEPS;
  return (
    <ol className={cn("grid gap-6 text-left", signedIn ? "sm:grid-cols-2" : "md:grid-cols-3", className)}>
      {steps.map(([title, text], index) => (
        <li className="flex min-w-0 gap-3" key={title}>
          <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-plate text-sm font-bold text-white" aria-hidden="true">{index + 1}</span>
          <div className="min-w-0">
            <h2 className="pt-1 text-base font-bold leading-6">{title}</h2>
            <p className="mt-1 text-sm leading-6 text-muted">{text}</p>
          </div>
        </li>
      ))}
    </ol>
  );
}
