"""Create a HitPay payment request for a live market.

    HITPAY_API_KEY=... python3 create_payment_request.py SG 49.90 order_123
    HITPAY_API_KEY=... python3 create_payment_request.py MY 120.00 order_124 --all-methods

Countries: SG, MY, PH, AU, HK. The preset is intersected with the methods
enabled on the account (GET /v1/payment-methods) before it is sent.
"""

import argparse
import json

import hitpay


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("country", choices=sorted(hitpay.COUNTRY_PRESETS))
    parser.add_argument("amount")
    parser.add_argument("reference_number")
    parser.add_argument("--redirect-url", default="https://example.com/checkout/complete")
    parser.add_argument("--all-methods", action="store_true",
                        help="omit payment_methods[] and offer every enabled method")
    args = parser.parse_args()

    if args.all_methods:
        result = hitpay.create_payment_request(
            amount=args.amount,
            currency=hitpay.COUNTRY_PRESETS[args.country]["currency"],
            reference_number=args.reference_number,
            redirect_url=args.redirect_url,
        )
    else:
        result = hitpay.create_country_payment_request(
            args.country,
            amount=args.amount,
            reference_number=args.reference_number,
            redirect_url=args.redirect_url,
        )

    # Persist result["id"] against your order before redirecting the buyer.
    print(json.dumps({k: result.get(k) for k in ("id", "status", "payment_methods", "url")}, indent=2))


if __name__ == "__main__":
    main()
