import Image from "next/image";
import { LOGO_SRC } from "@/constants/assets";
import { cn } from "@/lib/utils";

const sizeStyles = {
  sm: "h-9 w-auto max-w-[9.5rem]",
  md: "h-14 w-auto max-w-[11rem]",
  lg: "h-24 w-auto max-w-[14rem]",
} as const;

type AppLogoProps = {
  size?: keyof typeof sizeStyles;
  className?: string;
  priority?: boolean;
};

export function AppLogo({
  size = "md",
  className,
  priority = false,
}: AppLogoProps) {
  return (
    <Image
      src={LOGO_SRC}
      alt="Parak"
      width={1024}
      height={1024}
      priority={priority}
      className={cn("object-contain object-left", sizeStyles[size], className)}
    />
  );
}
