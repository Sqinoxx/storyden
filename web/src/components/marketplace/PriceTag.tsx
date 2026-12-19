import { Listing, ListingStatus } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";
import {
  activePriceDrop,
  formatCents,
  formatListingPrice,
} from "@/lib/marketplace/marketplace";
import { cx } from "@/styled-system/css";

import styles from "./PriceTag.module.css";

type Props = {
  listing: Pick<
    Listing,
    "price" | "price_type" | "status" | "is_expired" | "price_drop"
  >;
  size?: "sm" | "lg";
  className?: string;
  "data-testid"?: string;
};

export function PriceTag({ listing, size = "sm", className, ...rest }: Props) {
  const t = useTranslation();
  const inactive = listing.is_expired || listing.status === ListingStatus.sold;
  const drop = inactive ? undefined : activePriceDrop(listing);

  return (
    <span
      className={cx(
        styles["tag"],
        size === "lg" && styles["large"],
        inactive && styles["muted"],
        drop && styles["reduced"],
        className,
      )}
      {...rest}
    >
      {drop && (
        <s className={styles["previous"]} data-testid="listing-previous-price">
          <span className={styles["srOnly"]}>
            {t.marketplace.priceDrop.previousLabel}
          </span>
          {formatCents(drop.previous_price)}
        </s>
      )}
      <span className={styles["amount"]}>{formatListingPrice(t, listing)}</span>
    </span>
  );
}
