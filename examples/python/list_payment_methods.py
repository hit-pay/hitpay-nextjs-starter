"""List the payment methods on the account for one currency.

    HITPAY_API_KEY=... python3 list_payment_methods.py aud
"""

import sys

import hitpay


def main() -> None:
    currency = sys.argv[1] if len(sys.argv) > 1 else "sgd"
    for method in hitpay.list_payment_methods(currency):
        print(f"{method['code']:<28} {method['status']:<22} {method.get('name') or ''}")


if __name__ == "__main__":
    main()
