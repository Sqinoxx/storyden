import { Listing, ListingStatus } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";
import { formatListingPrice } from "@/lib/marketplace/marketplace";
import { cx } from "@/styled-system/css";

import styles from "./PriceTag.module.css";

type Props = {
  listing: Pick<Listing, "price" | "price_type" | "status" | "is_expired">;
  size?: "sm" | "lg";
  className?: string;
  "data-testid"?: string;
};

export function PriceTag({ listing, size = "sm", className, ...rest }: Props) {
  const t = useTranslation();
  const inactive = listing.is_expired || listing.status === ListingStatus.sold;

  return (
    <span
      className={cx(
        styles["tag"],
        size === "lg" && styles["large"],
        inactive && styles["muted"],
        className,
      )}
      {...rest}
    >
      <span className={styles["amount"]}>{formatListingPrice(t, listing)}</span>
    </span>
  );
}
