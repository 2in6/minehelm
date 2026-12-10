import { Box, FileText, Flame, Gem, Hammer, Layers, PackagePlus } from "lucide-react";

const icons = {
  paper: FileText,
  vanilla: Box,
  fabric: Layers,
  purpur: Gem,
  forge: Hammer,
  neoforge: Flame,
  custom: PackagePlus,
} as const;

export function ProviderIcon({ provider, size = 16 }: { provider: string; size?: number }) {
  const Icon = icons[provider as keyof typeof icons] ?? Box;
  return <Icon size={size} />;
}
