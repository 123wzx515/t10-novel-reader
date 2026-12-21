import unittest

from core import decode_txt, import_txt


class TextEncodingTests(unittest.TestCase):
    def test_import_recovers_utf8_bom_with_truncated_final_character(self):
        original = "這是一個測試段落。"
        data = original.encode("utf-8-sig") + b"\xe4\xb8"

        book = import_txt(data, "sample.txt")

        self.assertEqual(book["text"], original + "\ufffd")
        self.assertEqual(book["encoding"], "UTF-8 (BOM)")
        self.assertIn("无效字节", book["warning"])

    def test_big5_import_penalizes_private_use_characters_in_wrong_decoding(self):
        original = "第一章 測試文字"
        data = original.encode("big5")

        # Both legacy codecs accept these bytes. GB18030 produces private-use glyphs.
        self.assertIn("\ue5e6", data.decode("gb18030"))

        book = import_txt(data, "sample.txt")
        self.assertEqual(book["text"], original)
        self.assertEqual(book["encoding"], "Big5")
        self.assertEqual(book["warning"], "")

    def test_warns_when_legacy_decodings_tie_with_different_text(self):
        data = "走路".encode("big5")
        text, encoding, warning = decode_txt(data)
        self.assertEqual(text, data.decode("gb18030"))
        self.assertEqual(encoding, "GB18030/GBK")
        self.assertIn("编码识别把握不大", warning)

    def test_decodes_utf16_without_bom_in_both_byte_orders(self):
        text = "This is a sample chapter. " * 4
        for codec in ("utf-16-be", "utf-16-le"):
            with self.subTest(codec=codec):
                self.assertEqual(decode_txt(text.encode(codec)), (text, "UTF-16", ""))

    def test_decodes_other_supported_encodings(self):
        cases = (
            ("utf-8", "UTF-8", "第一章 测试文本"),
            ("utf-8-sig", "UTF-8 (BOM)", "第一章 测试文本"),
            ("utf-16", "UTF-16", "第一章 测试文本"),
            ("gbk", "GB18030/GBK", "第一章 测试文本"),
            ("gb18030", "GB18030/GBK", "常用中文𠀀"),
            ("big5", "Big5", "這是一本書"),
        )
        for codec, label, text in cases:
            with self.subTest(codec=codec):
                self.assertEqual(decode_txt(text.encode(codec)), (text, label, ""))
