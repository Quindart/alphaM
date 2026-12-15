import { Toaster as Sonner, type ToasterProps } from "sonner";

export function Toaster(props: ToasterProps) {
  return (
    <Sonner
      className="toaster group"
      style={{
        "--normal-bg": "var(--color-surface-raised)",
        "--normal-text": "var(--color-text)",
        "--normal-border": "var(--color-border-strong)",
        "--border-radius": "2px",
      } as React.CSSProperties}
      {...props}
    />
  );
}
