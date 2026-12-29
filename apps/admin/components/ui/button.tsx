import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";
import { LoaderCircle } from "lucide-react";
import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

export const buttonVariants = cva(
  "inline-flex max-w-full shrink-0 items-center justify-center gap-2 rounded-xl border text-center font-semibold no-underline transition-[color,background-color,border-color,box-shadow,transform] duration-150 active:translate-y-px focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-plate focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-55 aria-disabled:pointer-events-none aria-disabled:opacity-55 [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        primary: "border-brand bg-brand text-white hover:border-brand-dark hover:bg-brand-dark",
        secondary: "border-edge bg-white text-ink hover:border-ink/40 hover:bg-canvas",
        soft: "border-transparent bg-brand-soft text-brand-dark hover:border-brand/20",
        ghost: "border-transparent bg-transparent text-muted hover:bg-canvas hover:text-ink",
        danger: "border-danger/30 bg-white text-danger hover:border-danger hover:bg-danger hover:text-white",
        link: "h-auto min-h-0 border-transparent bg-transparent p-0 text-brand underline-offset-4 hover:text-brand-dark hover:underline",
        inverse: "border-white bg-white text-brand-deep hover:bg-brand-soft focus-visible:ring-white/30",
      },
      size: {
        sm: "min-h-11 px-3.5 py-2 text-sm",
        md: "min-h-12 px-5 py-3 text-sm",
        lg: "min-h-14 px-6 py-3.5 text-base",
        icon: "size-11 p-0",
      },
      block: { true: "w-full" },
    },
    compoundVariants: [{ variant: "link", className: "min-h-0 px-0 py-0" }],
    defaultVariants: { variant: "primary", size: "md" },
  },
);

type ButtonProps = ComponentProps<"button"> & VariantProps<typeof buttonVariants> & {
  /** Renders the single child (for example a Link) with the button styles. */
  asChild?: boolean;
  loading?: boolean;
};

export function Button({ className, variant, size, block, asChild, loading, disabled, children, type, ...props }: ButtonProps) {
  const classes = cn(buttonVariants({ variant, size, block }), className);
  if (asChild) return <Slot data-slot="button" className={classes} {...props}>{children}</Slot>;
  return (
    <button data-slot="button" className={classes} type={type ?? "button"} disabled={disabled || loading} aria-busy={loading || undefined} {...props}>
      {loading && <LoaderCircle className="size-4 animate-spin" aria-hidden="true" />}
      {children}
    </button>
  );
}
