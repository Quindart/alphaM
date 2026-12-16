import * as React from "react";
import { Slot } from "radix-ui";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap rounded-sm text-sm font-medium transition-colors outline-none focus-visible:ring-1 focus-visible:ring-border-strong disabled:pointer-events-none disabled:text-text-disabled cursor-pointer",
  {
    variants: {
      variant: {
        default: "bg-primary text-bg hover:bg-primary/90",
        outline: "border border-border-strong bg-transparent text-text hover:bg-surface-raised",
        ghost: "text-text hover:bg-surface-raised",
        destructive: "bg-down text-text hover:bg-down/90",
      },
      size: { default: "h-8 px-3", sm: "h-6 px-2 text-xs", lg: "h-10 px-5" },
    },
    defaultVariants: { variant: "default", size: "default" },
  },
);

function Button({
  className, variant, size, asChild = false, ...props
}: React.ComponentProps<"button"> & VariantProps<typeof buttonVariants> & { asChild?: boolean }) {
  const Comp = asChild ? Slot.Root : "button";
  return <Comp data-slot="button" className={cn(buttonVariants({ variant, size, className }))} {...props} />;
}

export { Button, buttonVariants };
