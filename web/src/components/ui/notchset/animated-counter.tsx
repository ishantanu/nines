import { Text } from "@astryxdesign/core/Text";
import type { ComponentProps } from "react";

// Shows the exact formatted measured value. Never interpolate or animate
// between SLI values; an unavailable value says so rather than showing zero.
export function AnimatedCounter({
  value,
  className,
  type,
  format = (n: number) => Math.round(n).toLocaleString("en-US"),
}: {
  value: number;
  format?: (value: number) => string;
  className?: string;
  type?: ComponentProps<typeof Text>["type"];
}) {
  return (
    <Text
      as="span"
      type={type}
      data-slot="animated-counter"
      className={`tabular-nums ${className ?? ""}`.trim()}
    >
      {Number.isFinite(value) ? format(value) : "Unavailable"}
    </Text>
  );
}
