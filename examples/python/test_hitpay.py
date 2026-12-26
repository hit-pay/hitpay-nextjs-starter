"""Offline tests: python3 -m unittest test_hitpay.py"""

import hashlib
import hmac
import unittest

import hitpay


class WebhookTests(unittest.TestCase):
    def test_signature(self):
        body = b'{"id":"abc","status":"completed"}'
        sig = hmac.new(b"salt", body, hashlib.sha256).hexdigest()
        self.assertTrue(hitpay.verify_signature(body, sig, "salt"))
        self.assertFalse(hitpay.verify_signature(body + b" ", sig, "salt"))
        self.assertFalse(hitpay.verify_signature(body, None, "salt"))

    def test_event_key(self):
        payload = {"id": "ch_1", "reference_number": "order_1", "updated_at": "2026-01-01T00:00:00+08:00"}
        self.assertEqual(hitpay.event_key("charge", "created", payload), "charge.created:ch_1:order_1:")
        self.assertEqual(hitpay.event_key("charge", "updated", payload),
                         "charge.updated:ch_1:order_1:2026-01-01T00:00:00+08:00")


class PresetTests(unittest.TestCase):
    def test_resolve_filters_to_enabled(self):
        discovered = [
            {"code": "stripe_au", "name": "Visa, Mastercard", "status": "enabled"},
            {"code": "card_present", "name": "Card Terminal", "status": "enabled"},
            {"code": "alipay", "status": "enabled"},
            {"code": "paynow_online", "status": "enabled"},
            {"code": "duitnow", "status": "pending_approval"},
            {"code": "wechat_pay", "status": "disabled"},
        ]
        self.assertEqual(hitpay.resolve_methods("AU", discovered), ["stripe_au", "alipay", "paynow_online"])

    def test_no_payid(self):
        for preset in hitpay.COUNTRY_PRESETS.values():
            for code in preset["methods"]:
                self.assertNotIn("payid", code)


if __name__ == "__main__":
    unittest.main()
