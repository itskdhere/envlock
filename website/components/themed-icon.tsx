import type { ComponentType, SVGProps } from "react";

type Props = Omit<SVGProps<SVGSVGElement>, "ref">;

// For one-colour logos, which disappear on one theme in any single theSVG variant.
export function themed(
  Icon: ComponentType<Props & { variant?: "light" | "dark" }>,
  { className = "", ...props }: Props = {}
) {
  return (
    <>
      <Icon variant="light" {...props} className={`dark:hidden ${className}`} />
      <Icon
        variant="dark"
        {...props}
        className={`hidden dark:block ${className}`}
      />
    </>
  );
}
