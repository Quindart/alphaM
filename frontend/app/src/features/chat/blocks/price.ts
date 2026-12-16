/** VN price colour: ceiling/floor/up/down/reference, as Tailwind text classes. */
export function priceTone(price: number, ref: number, ceil?: number, floor?: number): string {
  if (ceil !== undefined && price >= ceil) return "text-ceiling";
  if (floor !== undefined && price <= floor) return "text-floor";
  if (price > ref) return "text-up";
  if (price < ref) return "text-down";
  return "text-ref";
}
