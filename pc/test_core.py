import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from core import (
    UNREAD,
    LocalStore,
    RemoteBook,
    decode_txt,
    format_chars,
    format_progress,
    is_heading_line,
    normalize_text,
)


class TextImportTests(unittest.TestCase):
    def test_decodes_supported_encodings(self):
        cases = [
            ("utf-8", "UTF-8", "第一章 测试文本"),
            ("utf-8-sig", "UTF-8 (BOM)", "第一章 测试文本"),
            ("gbk", "GB18030/GBK", "第一章 测试文本"),
            ("big5", "Big5", "這是一本書"),
            ("utf-16", "UTF-16", "第一章 测试文本"),
        ]
        for encoding, label, text in cases:
            with self.subTest(encoding=encoding):
                self.assertEqual(decode_txt(text.encode(encoding)), (text, label, ""))

    def test_empty_input_is_rejected(self):
        with self.assertRaises(ValueError):
            decode_txt(b"")

    def test_normalizes_line_endings_and_preserves_paragraph_breaks(self):
        text = (
            "第一章 测试\r\nThis line is long enough to wrap\r\n"
            "onto another line.\r　Indented paragraph.\r\n\r\nSeparate block."
        )
        normalized, stats = normalize_text(text)
        self.assertEqual(
            normalized,
            "第一章 测试\nThis line is long enough to wrap onto another line.\n"
            "Indented paragraph.\nSeparate block.",
        )
        self.assertEqual(stats, {"paragraphs": 4, "merges": 1, "blocks": 2})

    def test_chapter_headings(self):
        for title in ("  第一章 测试", "第１２回", "尾声"):
            with self.subTest(title=title):
                self.assertTrue(is_heading_line(title))
        for line in ("", "测试正文。", "第一章" + "测" * 30):
            with self.subTest(line=line):
                self.assertFalse(is_heading_line(line))


class LocalStoreTests(unittest.TestCase):
    def test_import_update_and_delete_survive_reopening_store(self):
        with TemporaryDirectory() as temp:
            directory = Path(temp)
            source = directory / "测试文本.txt"
            source.write_bytes("测试正文。\r\n\r\n测试段落。".encode("utf-8"))
            library = directory / "library"

            store = LocalStore(library)
            book, info = store.add_txt(source)
            self.assertEqual(book.title, "测试文本")
            self.assertEqual(book.encoding, "UTF-8")
            self.assertEqual(info["paragraphs"], 2)
            text_path = store.text_path(book.id)
            self.assertEqual(text_path.read_text(encoding="utf-8"), "测试正文。\n测试段落。")

            reopened = LocalStore(library)
            self.assertEqual(reopened.get(book.id), book)
            reopened.update(book.id, " 新标题 ", " 测试作者 ")
            updated = LocalStore(library).get(book.id)
            self.assertEqual((updated.title, updated.author), ("新标题", "测试作者"))

            reopened.remove([book.id])
            self.assertFalse(text_path.exists())
            self.assertIsNone(LocalStore(library).get(book.id))
            self.assertTrue(source.exists())


class FormatTests(unittest.TestCase):
    def test_format_chars(self):
        for chars, expected in ((0, "—"), (9999, "9999"), (10000, "1.0 万"), (12600, "1.3 万")):
            with self.subTest(chars=chars):
                self.assertEqual(format_chars(chars), expected)

    def test_format_progress(self):
        for chars, position, progress, expected in (
            (0, 10, 25, UNREAD),
            (100, 0, 25, UNREAD),
            (100, 25, 25, "已读 25%"),
            (100, 100, 100, "已读完"),
        ):
            with self.subTest(chars=chars, position=position, progress=progress):
                book = RemoteBook("test", "测试", chars=chars, raw_pos=position, progress=progress)
                self.assertEqual(format_progress(book), expected)
