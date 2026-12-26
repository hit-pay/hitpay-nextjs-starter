"""Zero-dependency HitPay REST client (Python 3.9+, stdlib only).

Covers payment requests, runtime payment method discovery, webhook signature
verification, and payment-to-payout reconciliation.

Environment variables:
    HITPAY_API_KEY       Business API key (Developers page in the dashboard).
    HITPAY_WEBHOOK_SALT  Salt of the webhook endpoint (Developers > Webhook Endpoints).
    HITPAY_ENV           "sandbox" (default) or "live".
"""

from __future__ import annotations

import hashlib
import hmac
import json
import os
import re
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Dict, Iterator, List, Optional

SANDBOX_BASE_URL = "https://api.sandbox.hit-pay.com"
LIVE_BASE_URL = "https://api.hit-pay.com"

# Per-country presets for the live HitPay markets.
#
# - "methods" are sent as payment_methods[] once runtime discovery confirms
#   they are enabled on the account.
# - "discover_card": the card code differs per account in AU and HK, so it is
#   read from GET /v1/payment-methods?currency=<ccy> instead of hard-coded.
# - "verify_first": only sent when discovery returns it as enabled.
#
# Borderless QR rails (paynow_online, duitnow, qrph_netbank, gcash_qr) are paid
# by the customer in their home currency and settled to you in AUD or HKD.
COUNTRY_PRESETS: Dict[str, Dict[str, Any]] = {
    "SG": {
        "currency": "SGD",
        "methods": ["card", "paynow_online", "grabpay_direct"],
    },
    "MY": {
        "currency": "MYR",
        "methods": ["card", "fpx", "duitnow", "touch_n_go"],
    },
    "PH": {
        # PHP only: no multi-currency or USD card acceptance.
        # Apple Pay and Google Pay are accepted on HitPay terminals only.
        "currency": "PHP",
        "methods": ["card_cybersource", "qrph_netbank", "gcash", "gcash_qr"],
    },
    "AU": {
        # No Australian domestic alternative payment methods are offered.
        "currency": "AUD",
        "discover_card": True,
        "methods": ["paynow_online", "duitnow", "qrph_netbank", "gcash_qr"],
        "verify_first": ["wechat_pay"],
    },
    "HK": {
        "currency": "HKD",
        "discover_card": True,
        "methods": ["alipay", "wechat_pay", "paynow_online", "duitnow", "qrph_netbank", "gcash_qr"],
    },
}


class HitPayError(Exception):
    def __init__(self, status: int, body: str):
        super().__init__(f"HitPay API error {status}: {body}")
        self.status = status
        self.body = body


def base_url() -> str:
    return LIVE_BASE_URL if os.environ.get("HITPAY_ENV") == "live" else SANDBOX_BASE_URL


def _request(method: str, path: str, query: Optional[Dict[str, Any]] = None,
             form: Optional[List[tuple]] = None) -> Any:
    api_key = os.environ["HITPAY_API_KEY"]
    url = base_url() + path
    if query:
        url += "?" + urllib.parse.urlencode({k: v for k, v in query.items() if v is not None})
    headers = {
        "X-BUSINESS-API-KEY": api_key,
        "X-Requested-With": "XMLHttpRequest",
        "Accept": "application/json",
    }
    data = None
    if form is not None:
        data = urllib.parse.urlencode(form).encode()
        headers["Content-Type"] = "application/x-www-form-urlencoded"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=30) as res:
            return json.loads(res.read() or b"null")
    except urllib.error.HTTPError as err:
        raise HitPayError(err.code, err.read().decode(errors="replace")) from None


# --- Payment method discovery -------------------------------------------------

def list_payment_methods(currency: str) -> List[Dict[str, Any]]:
    """GET /v1/payment-methods?currency=<ccy>. Only status == "enabled" can take payments now."""
    return _request("GET", "/v1/payment-methods", {"currency": currency.lower()})["data"]


def _is_online_card(method: Dict[str, Any]) -> bool:
    code = method.get("code") or ""
    name = method.get("name") or ""
    if "present" in code or "reader" in code:
        return False
    return "card" in code or bool(re.search(r"card|visa|mastercard", name, re.I))


def resolve_methods(country: str, discovered: List[Dict[str, Any]]) -> List[str]:
    """Intersect a country preset with the methods enabled on this account."""
    preset = COUNTRY_PRESETS[country]
    enabled = [m for m in discovered if m.get("status") == "enabled"]
    enabled_codes = {m["code"] for m in enabled}
    wanted: List[str] = []
    if preset.get("discover_card"):
        override = os.environ.get("HITPAY_CARD_METHOD_CODE")
        wanted += [override] if override else [m["code"] for m in enabled if _is_online_card(m)]
    wanted += preset["methods"] + preset.get("verify_first", [])
    seen: set = set()
    return [c for c in wanted if c in enabled_codes and not (c in seen or seen.add(c))]


# --- Payment requests ---------------------------------------------------------

def create_payment_request(*, amount: str, currency: str, reference_number: str,
                           redirect_url: str, payment_methods: Optional[List[str]] = None,
                           email: Optional[str] = None, name: Optional[str] = None,
                           purpose: Optional[str] = None) -> Dict[str, Any]:
    """POST /v1/payment-requests. Store the returned id, then redirect the buyer to url.

    Omit payment_methods to offer every method enabled on the account.
    """
    form: List[tuple] = [
        ("amount", amount),
        ("currency", currency),
        ("reference_number", reference_number),
        ("redirect_url", redirect_url),
    ]
    for code in payment_methods or []:
        form.append(("payment_methods[]", code))
    for key, value in (("email", email), ("name", name), ("purpose", purpose)):
        if value:
            form.append((key, value))
    return _request("POST", "/v1/payment-requests", form=form)


def create_country_payment_request(country: str, *, amount: str, reference_number: str,
                                   redirect_url: str, **extra: Any) -> Dict[str, Any]:
    preset = COUNTRY_PRESETS[country]
    methods = resolve_methods(country, list_payment_methods(preset["currency"]))
    return create_payment_request(amount=amount, currency=preset["currency"],
                                  reference_number=reference_number, redirect_url=redirect_url,
                                  payment_methods=methods or None, **extra)


# --- Webhooks -----------------------------------------------------------------

def verify_signature(raw_body: bytes, signature: Optional[str], salt: str) -> bool:
    """HMAC-SHA256 of the raw request body, keyed with the webhook endpoint's salt."""
    if not signature:
        return False
    expected = hmac.new(salt.encode(), raw_body, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, signature)


def event_key(event_object: str, event_type: str, payload: Dict[str, Any]) -> str:
    """Deduplication key: <object>.<type>:<id>:<reference_number>[:<updated_at> for *.updated]."""
    name = f"{event_object}.{event_type}"
    updated_at = (payload.get("updated_at") or "") if event_type == "updated" else ""
    return ":".join([name, str(payload.get("id", "")), payload.get("reference_number") or "", updated_at])


# --- Reconciliation -----------------------------------------------------------

def get_payment_request(request_id: str) -> Dict[str, Any]:
    return _request("GET", f"/v1/payment-requests/{request_id}")


def get_charge(charge_id: str) -> Dict[str, Any]:
    return _request("GET", f"/v1/charges/{charge_id}")


def list_payment_attempts(charge_id: str, status: Optional[str] = None) -> List[Dict[str, Any]]:
    return _request("GET", f"/v1/charges/{charge_id}/payment-attempts", {"status": status})["data"]


def iter_payout_charges(payout_id: str, per_page: int = 100) -> Iterator[Dict[str, Any]]:
    """GET /v1/payouts/{payout_id}/charges, following the cursor until exhausted."""
    cursor: Optional[str] = None
    while True:
        page = _request("GET", f"/v1/payouts/{payout_id}/charges",
                        {"per_page": per_page, "cursor": cursor})
        yield from page.get("data", [])
        cursor = (page.get("meta") or {}).get("next_cursor") or page.get("next_cursor")
        if not cursor:
            return
