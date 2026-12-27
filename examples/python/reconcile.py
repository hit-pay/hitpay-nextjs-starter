"""Trace a payment from order to bank payout.

    HITPAY_API_KEY=... python3 reconcile.py payment-request <request_id>
    HITPAY_API_KEY=... python3 reconcile.py payout <payout_id>

Match on IDs, not amounts.
"""

import json
import sys

import hitpay


def reconcile_payment_request(request_id: str) -> dict:
    request = hitpay.get_payment_request(request_id)
    charges = []
    for payment in request.get("payments") or []:
        charge = hitpay.get_charge(payment["id"])
        attempts = hitpay.list_payment_attempts(payment["id"])
        charges.append({
            "charge_id": charge["id"],
            "status": charge.get("status"),
            "amount": charge.get("amount"),
            "currency": charge.get("currency"),
            "all_inclusive_fee": charge.get("all_inclusive_fee"),
            "failed_attempts": [
                {"id": a["id"], "failure": a.get("failure")} for a in attempts if a.get("status") == "failed"
            ],
        })
    return {
        "payment_request_id": request["id"],
        "reference_number": request.get("reference_number"),
        "status": request.get("status"),
        "charges": charges,
    }


def reconcile_payout(payout_id: str) -> dict:
    charge_ids = [c["id"] for c in hitpay.iter_payout_charges(payout_id)]
    # Mark each charge as settled by payout_id in your ledger.
    return {"payout_id": payout_id, "charge_ids": charge_ids}


if __name__ == "__main__":
    if len(sys.argv) != 3 or sys.argv[1] not in ("payment-request", "payout"):
        sys.exit(__doc__)
    kind, object_id = sys.argv[1], sys.argv[2]
    fn = reconcile_payment_request if kind == "payment-request" else reconcile_payout
    print(json.dumps(fn(object_id), indent=2))
