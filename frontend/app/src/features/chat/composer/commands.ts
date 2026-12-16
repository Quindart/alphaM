/** Slash commands (spec §2.3): insert a prompt template the user completes. */
export const COMMANDS = [
  { cmd: "/plan", hint: "Lập kế hoạch giao dịch", template: "Lập kế hoạch giao dịch swing cho mã " },
  { cmd: "/risk", hint: "Đánh giá rủi ro", template: "Đánh giá rủi ro hiện tại của " },
  { cmd: "/compare", hint: "So sánh các mã", template: "So sánh " },
  { cmd: "/analyze", hint: "Phân tích một mã", template: "Phân tích mã " },
] as const;

/** Commands matching a leading "/xxx" with no space yet; [] otherwise. */
export function matchCommands(text: string) {
  if (!text.startsWith("/") || /\s/.test(text)) return [];
  return COMMANDS.filter((c) => c.cmd.startsWith(text.toLowerCase()));
}
