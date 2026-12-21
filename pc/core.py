# -*- coding: utf-8 -*-
"""Core helpers for 词典笔小说阅读器: TXT import, ADB device control, local/remote library."""
from __future__ import annotations

import hashlib
import json
import os
import re
import shutil
import subprocess
import tempfile
import time
import unicodedata
from dataclasses import asdict, dataclass
from pathlib import Path
from typing import Any, Iterable

APP_NAME = "词典笔小说阅读器"

PC_DIR = Path(__file__).resolve().parent
DATA_DIR = PC_DIR / "data"
RUNTIME_DIR = PC_DIR / "runtime"
ADB_EXE = PC_DIR / "adb" / "adb.exe"
# Use a private ADB server port and private TEMP directory for the bundled adb.
# The default %TEMP%\adb.log can be locked by another/stale adb server, which
# makes "adb devices" fail with "cannot open ...\Temp\adb.log: Permission
# denied". Isolating our server avoids that failure entirely.
ADB_SERVER_PORT = "15037"
ADB_TMP_DIR = DATA_DIR / "adb_tmp"

REMOTE_DIR = "/mnt/app/novel"
REMOTE_READER = REMOTE_DIR + "/reader"
REMOTE_LIBRARY = REMOTE_DIR + "/library.tsv"
REMOTE_BOOKS = REMOTE_DIR + "/books"
REMOTE_LIST_SCRIPT = REMOTE_DIR + "/list_state.sh"
REMOTE_BOOT_HOOK = REMOTE_DIR + "/boot_hook.sh"
REMOTE_AUTOSTART = REMOTE_DIR + "/autostart"
REMOTE_DAEMOND = "/mnt/app/robot/tools/daemond"
REMOTE_DAEMOND_STOCK = REMOTE_DAEMOND + ".stock"
AUTOSTART_MARK = "novelreader-autostart"
READER_VERSION = "1.2.2"

LIBRARY_HEADER = "#id\ttitle\tauthor\tchars\tbytes"
UNREAD = "未读"


class ToolError(RuntimeError):
    """A user-facing error (file, ADB, or device failure)."""


class AdbError(ToolError):
    pass


# ---------------------------------------------------------------------------
# ADB
# ---------------------------------------------------------------------------

def _adb_path() -> Path:
    env = os.environ.get("ADB")
    if env and Path(env).exists():
        return Path(env)
    if ADB_EXE.exists():
        return ADB_EXE
    found = shutil.which("adb")
    if found:
        return Path(found)
    raise AdbError("找不到 adb.exe。请确认 pc/adb/adb.exe 存在。")


def _creationflags() -> int:
    if os.name == "nt":
        return getattr(subprocess, "CREATE_NO_WINDOW", 0)
    return 0


def _decode(data: bytes) -> str:
    if not data:
        return ""
    try:
        return data.decode("utf-8")
    except UnicodeDecodeError:
        try:
            return data.decode("gb18030", "replace")
        except Exception:
            return data.decode("utf-8", "replace")


def _adb_tmp_dir() -> Path:
    """Return a writable private temp directory for the bundled ADB server."""
    candidates: list[Path] = [ADB_TMP_DIR]
    local = os.environ.get("LOCALAPPDATA")
    if local:
        candidates.append(Path(local) / "词典笔小说阅读器" / "adb_tmp")
    candidates.append(Path(tempfile.gettempdir()) / "novelreader_adb_tmp")
    for d in candidates:
        try:
            d.mkdir(parents=True, exist_ok=True)
            probe = d / ".write_test"
            probe.write_text("ok", encoding="ascii")
            probe.unlink()
            return d
        except Exception:
            continue
    return ADB_TMP_DIR


def _adb_env() -> dict[str, str]:
    tmp = _adb_tmp_dir()
    env = os.environ.copy()
    env["TEMP"] = str(tmp)
    env["TMP"] = str(tmp)
    env["ANDROID_ADB_SERVER_PORT"] = ADB_SERVER_PORT
    env.pop("ADB_SERVER_SOCKET", None)
    return env


def _run_adb(args: list[str], serial: str | None = None, timeout: float = 20,
             binary: bool = False) -> bytes | str:
    cmd = [str(_adb_path())]
    if serial:
        cmd += ["-s", serial]
    cmd += args
    try:
        cp = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                            timeout=timeout, creationflags=_creationflags(),
                            env=_adb_env())
    except FileNotFoundError as e:
        raise AdbError(f"找不到 adb: {e}") from e
    except subprocess.TimeoutExpired as e:
        raise AdbError(f"ADB 命令超时：{' '.join(args[:2])}") from e
    out = cp.stdout or b""
    err = cp.stderr or b""
    if binary:
        return out
    text = _decode(out)
    etext = _decode(err)
    if cp.returncode != 0:
        detail = (etext or text).strip()
        raise AdbError(detail or f"ADB 命令失败（exit {cp.returncode}）")
    return text


def detect_device() -> tuple[str | None, str]:
    """Return (serial, state). state is 'device', 'unauthorized', 'offline', or ''."""
    text = _run_adb(["devices"], timeout=10)
    for line in text.splitlines():
        m = re.match(r"^(\S+)\s+(device|unauthorized|offline|recovery|sideload|bootloader)\s*$", line.strip())
        if m:
            return m.group(1), m.group(2)
    return None, ""


def adb_server_restart() -> None:
    try:
        _run_adb(["kill-server"], timeout=8)
    except Exception:
        pass
    try:
        _run_adb(["start-server"], timeout=12)
    except Exception:
        pass


# ---------------------------------------------------------------------------
# TXT import
# ---------------------------------------------------------------------------

# A compact set of common simplified Chinese characters used only for scoring
# encoding candidates (GB18030 vs Big5). It is not used for validation.
_COMMON_HANZI = set(
    "的一是不了在人有我他这个们中来上大为和国地到以说时要就出会可也你对生能而子那得于着下自之年过发后作里用道行所然家种事成方多经么去法学如都同现当没动面起看定天分还进好小部其些主样理心她本前开但因只从想实日军者意无力它与长把机十民第公此已工使情明性知全三又关点正业外将两高间由问很最重并物手应战向头文体政美相见被利什二等产或新己制身果加西斯月话合回特代内信表化老给世位次度门任常先海通教儿原东声提立及比员解水名真论处走义各入几口认条平系气题活尔更别打女变四神总何电数安少报才结反受目太量再感建务做接必场件计管期市直德资命山金指克许统区保至队形社便空决治展马科司五基眼书非则听白却界达光放强即像难且权思王象完设式色路记南品住告类求据程北边死张该交规万取拉格望觉术领共确传师观清今切院让识候带导争运笑飞风步改收根干造言联持组每济车亲极林服快办议往元英士证近失转夫令准布始怎呢存未远叫台单影具罗字爱击流备兵连调深商算质团集百需价花党华城石级整府离况亚请技际约示复病息究线似官火断精满支视消越器容照须九增研写称企八功吗包片史委乎查轻易早曾除农找装广显吧阿李标谈吃图念六引历首医局突专费号尽另周较注语仅考落青随选列武红响虽推势参希古众构房半节土投某案黑维革划敌致陈律足态护七兴派孩验责营星够章音跟志底站严巴例防族供效续施留讲型料终答紧黄绝奇察母京段依批群项故按河米围江织害斗双境客纪采举杀攻父苏密低朝友诉止细愿千值仍男钱破网热助倒育属坐帝限船脸职速刻乐否刚威毛状率甚独球般普怕弹校苦创假久错承印晚兰试股拿脑预谁益阳若哪微尼继送急血惊伤素药适波夜省初喜卫源食险待述陆习置居劳财环排福纳欢雷警获模充负云停木游龙树疑层冷洲冲射略范竟句室异激汉村哈策演简卡罪判担州静退既衣您宗积余痛检差富灵协角占配征修皮挥胜降阶审沉坚善妈刘读啊超免压银买皇养伊怀执副乱抗犯追帮宣佛岁航优怪香著田铁控税左右份穿艺背阵草脚概恶块顿敢守酒岛托央户烈洋哥索胡款靠评版宝座释景顾弟登货互付伯慢欧换闻危忙核暗姐介坏讨丽良序升监临亮露永呼味野架域沙掉括舰鱼杂误湾吉减编楚肯测败屋跑梦散温困剑渐封救贵枪缺楼县尚毫移娘朋画班智亦耳恩短掌恐遗固席松秘谢鲁遇康虑幸均销钟诗藏赶剧票损忽巨炮旧端探湖录叶春乡附吸予礼港雨呀板庭妇归睛饭额含顺输摇招婚脱补谓督毒油疗旅泽材灭逐莫笔亡鲜词圣择寻厂睡博勒烟授诺伦岸奥唐卖俄炸载洛健堂旁宫喝借君禁阴园谋避抓荣姑孙逃牙束跳顶玉镇雪午练迫爷篇肉嘴馆遍凡础洞卷坦牛宁纸诸训私庄祖丝翻暴森塔默握戏隐熟骨访弱蒙歌店鬼软典欲萨伙遭盘爸扩盖弄雄稳忘亿刺拥徒姆杨齐赛趣曲刀床迎冰虚玩析窗醒妻透购替塞努休虎扬途侵刑绿兄迅套贸毕唯谷轮库迹尤竞街促延震弃甲伟麻川申缓潜闪售灯针哲络抵朱埃抱鼓植纯夏忍页杰筑折郑贝尊吴秀混臣雅振染盛怒舞圆搞狂措姓残秋培迷诚宽宇猛摆梅毁伸摩盟末乃悲拍丁赵硬麦蒋操耶阻订彩抽赞魔纷沿喊违妹浪汇币丰蓝殊献桌啦瓦莱援译夺汽烧距裁偏符勇触课敬哭懂墙召罚侠厅拜巧侧韩冒债曼融惯享戴童犹乘挂奖绍厚纵障讯涉彻刊丈爆乌役描洗玛患妙镜唱烦签仙彼弗症仿倾牌陷鸟轰咱菜闭奋庆撤泪茶疾缘播朗杜奶季丹狗尾仪偷奔珠虫驻孔宜艾桥淡翼恨繁寒伴叹旦愈潮粮缩罢聚径恰挑袋灰捕徐珍幕映裂泰隔启尖忠累炎暂估泛荒偿横拒忆孤鼻闹羊呆厉衡胞零穷舍码赫婆魂灾洪腿胆津俗辩胸晓劲贫仁偶辑邦恢赖圈摸仰润堆碰艇稍迟辆废净凶署壁御奉旋冬矿抬蛋晨伏吹鸡倍糊秦盾杯租骑乏隆诊奴摄丧污渡旗甘耐凭扎抢绪粗肩梁幻菲皆碎宙叔岩荡综爬荷振"
)

_TERMINAL = set("。！？!?…：:；;”’」』】》）》〉.\"'")
_OPENING = set("“‘（《「『【〔〈")
_CLOSING = set("，。、；：？！…）》」』】”’")
_HEADING_RE = re.compile(r"^(第[0-9０-９零〇一二三四五六七八九十百千万两]+[章回节卷集部篇]|序章|楔子|引子|尾声|后记|番外)")
_DECOR_RE = re.compile(r"^[\-=*_~—\s]{3,}$|^[·•…]{3,}$")


def is_heading_line(s: str) -> bool:
    s = s.strip()
    return 0 < len(s) <= 32 and bool(_HEADING_RE.match(s))


def _cjk_score(text: str) -> float:
    chars = [c for c in text if "\u4e00" <= c <= "\u9fff"]
    # Decoding Big5 as GB18030 can introduce private-use glyphs alongside
    # common Hanzi. Count those glyphs against the candidate.
    private_use = sum(1 for c in text if unicodedata.category(c) == "Co")
    total = len(chars) + private_use
    if not total:
        return 0.0
    common = sum(1 for c in chars if c in _COMMON_HANZI)
    return (common - private_use) / total


def decode_txt(data: bytes) -> tuple[str, str, str]:
    """Decode a TXT file. Returns (text, encoding_label, warning)."""
    if not data:
        raise ValueError("文件是空的")
    warning = ""
    if data.startswith(b"\xef\xbb\xbf"):
        try:
            return data.decode("utf-8-sig"), "UTF-8 (BOM)", warning
        except UnicodeDecodeError:
            return (
                data.decode("utf-8-sig", errors="replace"),
                "UTF-8 (BOM)",
                "文件包含无效字节，已按 UTF-8 容错解码，损坏字符已替换。",
            )
    if data.startswith(b"\xff\xfe") or data.startswith(b"\xfe\xff"):
        try:
            return data.decode("utf-16"), "UTF-16", warning
        except UnicodeDecodeError:
            pass
    # In ASCII-heavy UTF-16 without a BOM, NULs usually mark the high byte.
    prefix = data[:400]
    if prefix.count(b"\x00") > 40:
        encodings = ("utf-16-le", "utf-16-be")
        if prefix[::2].count(b"\x00") > prefix[1::2].count(b"\x00"):
            encodings = ("utf-16-be", "utf-16-le")
        for enc in encodings:
            try:
                txt = data.decode(enc)
                return txt, "UTF-16", warning
            except UnicodeDecodeError:
                pass
    try:
        txt = data.decode("utf-8")
        if "\ufffd" not in txt:
            return txt, "UTF-8", warning
    except UnicodeDecodeError:
        pass

    candidates: list[tuple[float, str, str]] = []
    for enc, label in (("gb18030", "GB18030/GBK"), ("big5", "Big5")):
        try:
            txt = data.decode(enc)
            candidates.append((_cjk_score(txt), label, txt))
        except UnicodeDecodeError:
            continue
    if candidates:
        candidates.sort(key=lambda x: x[0], reverse=True)
        score, label, txt = candidates[0]
        tied = len(candidates) > 1 and candidates[1][0] == score and candidates[1][2] != txt
        if score < 0.22 or tied:
            warning = f"编码识别把握不大（按 {label} 解码），如出现乱码请换一个 TXT 版本。"
        return txt, label, warning
    # Last resort: keep something readable instead of failing.
    try:
        txt = data.decode("gb18030", "replace")
        warning = "无法确定 TXT 编码，已按 GB18030 容错解码，可能包含乱码。"
        return txt, "GB18030 (容错)", warning
    except Exception:
        return data.decode("utf-8", "replace"), "UTF-8 (容错)", "无法确定 TXT 编码，已按 UTF-8 容错解码。"


def _should_merge(prev: str, raw: str, line: str) -> bool:
    if raw[:1] in (" ", "\t", "\u3000"):
        return False
    if line[:1] in _CLOSING:
        return True
    if prev[-1] in _OPENING:
        return True
    if len(prev) < 24:
        return False
    if prev[-1] in _TERMINAL:
        return False
    return True


def normalize_text(text: str) -> tuple[str, dict[str, int]]:
    """Return paragraph-normalized text (one paragraph per line) and stats.

    Blank lines separate blocks. Inside a block, long lines that do not end in
    sentence-ending punctuation are treated as hard-wrapped continuations and
    joined. A line that starts with whitespace starts a new paragraph.
    """
    text = text.replace("\r\n", "\n").replace("\r", "\n").replace("\ufeff", "")
    text = unicodedata.normalize("NFC", text)
    paragraphs: list[str] = []
    merges = 0
    blocks = 0

    def flush(block: list[str]) -> None:
        nonlocal merges, blocks
        if not block:
            return
        blocks += 1
        current: str | None = None
        for raw in block:
            line = raw.strip()
            if not line:
                continue
            if is_heading_line(line):
                if current is not None:
                    paragraphs.append(current)
                    current = None
                paragraphs.append(line)
                continue
            if current is None:
                current = line
            elif _should_merge(current, raw, line):
                sep = ""
                if current and line and current[-1].isascii() and current[-1].isalnum() \
                        and line[0].isascii() and line[0].isalnum():
                    sep = " "
                current = current + sep + line
                merges += 1
            else:
                paragraphs.append(current)
                current = line
        if current is not None:
            paragraphs.append(current)

    block: list[str] = []
    for raw in text.split("\n"):
        s = raw.strip()
        if not s or _DECOR_RE.match(s):
            flush(block)
            block = []
        else:
            block.append(raw)
    flush(block)
    # A paragraph consisting only of whitespace should not occur.
    paragraphs = [p for p in paragraphs if p.strip()]
    return "\n".join(paragraphs), {"paragraphs": len(paragraphs), "merges": merges, "blocks": blocks}


def _clean_filename_title(stem: str) -> tuple[str, str]:
    """Best-effort title/author from a file name."""
    stem = unicodedata.normalize("NFC", stem).strip()
    author = ""
    m = re.search(r"(?:作\s*者|author)\s*[:：]\s*([^\s\[\]【】()（）]+)", stem, re.I)
    if m:
        author = m.group(1).strip().rstrip("著")
        stem = (stem[:m.start()] + " " + stem[m.end():]).strip()
    # Remove common download-site markers / edition tags.
    stem = re.sub(r"[\[\(【（][^\]\)】）]{0,16}(?:TXT|txt|全本|完结|精校|校对|下载|自制|整理)[^\]\)】）]{0,8}[\]\)】）]", " ", stem)
    stem = re.sub(r"\s+", " ", stem).strip(" -_—·[]【】()（）")
    if stem.startswith("《") and stem.endswith("》"):
        stem = stem[1:-1].strip()
    if not stem:
        stem = "未命名"
    return stem, author


def guess_title_author(text: str, filename: str) -> tuple[str, str]:
    title, author = _clean_filename_title(Path(filename).stem)
    if not author:
        head = "\n".join(text.splitlines()[:40])
        m = re.search(r"^\s*作\s*者\s*[:：]\s*(.{1,30}?)\s*$", head, re.M)
        if m:
            author = m.group(1).strip().rstrip("著")
            author = re.sub(r"\s+", " ", author)
    return title, author


def import_txt(data: bytes, filename: str) -> dict[str, Any]:
    text, encoding, warning = decode_txt(data)
    normalized, stats = normalize_text(text)
    if not normalized.strip():
        raise ValueError("没有找到可读的正文内容")
    title, author = guess_title_author(text, filename)
    return {
        "title": title,
        "author": author,
        "text": normalized,
        "chars": len(normalized),
        "encoding": encoding,
        "warning": warning,
        "paragraphs": stats["paragraphs"],
        "merges": stats["merges"],
    }


# ---------------------------------------------------------------------------
# Local library
# ---------------------------------------------------------------------------

@dataclass
class LocalBook:
    id: str
    title: str
    author: str = ""
    chars: int = 0
    bytes: int = 0
    source: str = ""
    added: float = 0.0
    encoding: str = ""

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)

    @classmethod
    def from_dict(cls, d: dict[str, Any]) -> "LocalBook":
        return cls(
            id=str(d.get("id", "")),
            title=str(d.get("title", "") or "未命名"),
            author=str(d.get("author", "") or ""),
            chars=int(d.get("chars", 0) or 0),
            bytes=int(d.get("bytes", 0) or 0),
            source=str(d.get("source", "") or ""),
            added=float(d.get("added", 0) or 0),
            encoding=str(d.get("encoding", "") or ""),
        )


class LocalStore:
    def __init__(self, data_dir: Path | str = DATA_DIR):
        self.data_dir = Path(data_dir)
        self.books_dir = self.data_dir / "books"
        self.index_path = self.data_dir / "library.json"
        self.books_dir.mkdir(parents=True, exist_ok=True)
        self.books: list[LocalBook] = self._load()

    def _load(self) -> list[LocalBook]:
        if not self.index_path.exists():
            return []
        try:
            raw = json.loads(self.index_path.read_text(encoding="utf-8"))
        except Exception:
            return []
        books = []
        for item in raw.get("books", []) if isinstance(raw, dict) else []:
            try:
                book = LocalBook.from_dict(item)
            except Exception:
                continue
            if book.id and (self.books_dir / f"{book.id}.txt").exists():
                books.append(book)
        return books

    def save(self) -> None:
        self.data_dir.mkdir(parents=True, exist_ok=True)
        tmp = self.index_path.with_suffix(".json.tmp")
        tmp.write_text(json.dumps({"version": 1, "books": [b.to_dict() for b in self.books]},
                                  ensure_ascii=False, indent=2), encoding="utf-8")
        tmp.replace(self.index_path)

    def get(self, book_id: str) -> LocalBook | None:
        for b in self.books:
            if b.id == book_id:
                return b
        return None

    def text_path(self, book_id: str) -> Path:
        return self.books_dir / f"{book_id}.txt"

    def add_txt(self, path: Path | str) -> tuple[LocalBook, dict[str, Any]]:
        path = Path(path)
        data = path.read_bytes()
        info = import_txt(data, path.name)
        book_id = "b_" + hashlib.sha1(
            f"{info['title']}|{info['author']}|{time.time_ns()}".encode("utf-8")
        ).hexdigest()[:10]
        text = info["text"]
        (self.books_dir / f"{book_id}.txt").write_text(text, encoding="utf-8")
        book = LocalBook(
            id=book_id,
            title=info["title"],
            author=info["author"],
            chars=len(text),
            bytes=len(text.encode("utf-8")),
            source=str(path),
            added=time.time(),
            encoding=info["encoding"],
        )
        self.books.append(book)
        self.save()
        return book, info

    def remove(self, ids: Iterable[str]) -> None:
        ids = set(ids)
        self.books = [b for b in self.books if b.id not in ids]
        for book_id in ids:
            try:
                (self.books_dir / f"{book_id}.txt").unlink()
            except FileNotFoundError:
                pass
        self.save()

    def update(self, book_id: str, title: str, author: str) -> LocalBook | None:
        book = self.get(book_id)
        if book is None:
            return None
        book.title = title.strip() or "未命名"
        book.author = author.strip()
        self.save()
        return book


# ---------------------------------------------------------------------------
# Remote library / device
# ---------------------------------------------------------------------------

@dataclass
class RemoteBook:
    id: str
    title: str
    author: str = ""
    chars: int = 0
    bytes: int = 0
    progress: int = 0  # percent, 0..100
    raw_pos: int = 0

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


def _sanitize_field(s: str) -> str:
    return re.sub(r"[\t\r\n]+", " ", s or "").strip()


def parse_library(text: str) -> list[dict[str, Any]]:
    out = []
    for line in text.splitlines():
        line = line.strip("\r")
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        fields = line.split("\t")
        if not fields or not fields[0].strip():
            continue
        if not validate_book_id(fields[0].strip()):
            continue
        entry = {
            "id": fields[0].strip(),
            "title": fields[1].strip() if len(fields) > 1 else "",
            "author": fields[2].strip() if len(fields) > 2 else "",
            "chars": 0,
            "bytes": 0,
        }
        if len(fields) > 3:
            try:
                entry["chars"] = int(fields[3].strip())
            except ValueError:
                pass
        if len(fields) > 4:
            try:
                entry["bytes"] = int(fields[4].strip())
            except ValueError:
                pass
        if entry["title"] == "":
            entry["title"] = entry["id"]
        out.append(entry)
    return out


def format_library(entries: Iterable[RemoteBook]) -> str:
    lines = [LIBRARY_HEADER]
    for e in entries:
        lines.append("\t".join([
            _sanitize_field(e.id), _sanitize_field(e.title), _sanitize_field(e.author),
            str(max(0, int(e.chars))), str(max(0, int(e.bytes))),
        ]))
    return "\n".join(lines) + "\n"


class Device:
    def __init__(self, serial: str):
        self.serial = serial

    def shell(self, command: str, timeout: float = 20) -> str:
        return str(_run_adb(["shell", command], serial=self.serial, timeout=timeout))

    def push(self, local: Path | str, remote: str, timeout: float = 120) -> None:
        _run_adb(["push", str(local), remote], serial=self.serial, timeout=timeout)

    def version(self) -> str:
        try:
            return self.shell(f"{REMOTE_READER} --version", timeout=8).strip()
        except AdbError:
            return ""

    def stop(self, ignore_errors: bool = False) -> None:
        try:
            self.shell(f"{REMOTE_READER} --stop", timeout=12)
        except AdbError:
            if not ignore_errors:
                raise

    def ensure_runtime(self) -> str:
        self.shell(f"mkdir -p {REMOTE_BOOKS}", timeout=10)
        current = self.version()
        expected = f"novelreader {READER_VERSION}"
        if current != expected:
            # Stop any running version before replacing the executable.
            self.stop(ignore_errors=True)
            local = RUNTIME_DIR / "reader"
            if not local.exists():
                raise AdbError(f"电脑端缺少阅读器程序：{local}")
            self.push(local, REMOTE_READER, timeout=180)
            self.shell(f"chmod 755 {REMOTE_READER}", timeout=10)
            current = self.version()
            if current != expected:
                raise AdbError(f"阅读器安装失败（设备返回：{current or '无输出'}）")
        script = RUNTIME_DIR / "list_state.sh"
        if script.exists():
            self.push(script, REMOTE_LIST_SCRIPT, timeout=20)
            self.shell(f"chmod 755 {REMOTE_LIST_SCRIPT}", timeout=10)
        # Keep the boot hook current when the standalone entry is enabled, so
        # fixes to it apply on the next boot without toggling the entry.
        if self.autostart_enabled():
            hook = RUNTIME_DIR / "boot_hook.sh"
            if hook.exists():
                self.push(hook, REMOTE_BOOT_HOOK, timeout=20)
                self.shell(f"chmod 755 {REMOTE_BOOT_HOOK}", timeout=10)
        return current

    def _remote_yes(self, test: str, timeout: float = 10) -> bool:
        out = self.shell(f"if {test}; then echo yes; else echo no; fi", timeout=timeout)
        return out.strip().endswith("yes")

    def autostart_enabled(self) -> bool:
        """True when the standalone boot entry is installed and switched on."""
        return self._remote_yes(
            f"[ -f {REMOTE_AUTOSTART} ] && grep -q {AUTOSTART_MARK} {REMOTE_DAEMOND}"
        )

    def install_autostart(self) -> bool:
        """Install the boot hook and switch the standalone entry on.

        The stock /mnt/app/robot/tools/daemond is backed up to daemond.stock
        and replaced by a small wrapper that execs the stock binary after
        starting the boot hook. The stock robot_run is never modified.
        The new daemond is put in place with a rename so replacing the file of
        the currently running daemon does not hit "Text file busy".
        """
        hook = RUNTIME_DIR / "boot_hook.sh"
        wrapper = RUNTIME_DIR / "daemond_wrapper.sh"
        for p in (hook, wrapper):
            if not p.exists():
                raise AdbError(f"电脑端缺少独立入口文件：{p}")
        is_wrapper = self._remote_yes(f"grep -q {AUTOSTART_MARK} {REMOTE_DAEMOND}")
        has_stock = self._remote_yes(f"[ -f {REMOTE_DAEMOND_STOCK} ]")
        if is_wrapper and not has_stock:
            raise ToolError("独立入口状态异常：找不到原版 daemond 备份，未做改动。")
        if not is_wrapper and not has_stock:
            self.shell(
                f"cp -p {REMOTE_DAEMOND} {REMOTE_DAEMOND_STOCK} && "
                f"chmod 777 {REMOTE_DAEMOND_STOCK}",
                timeout=15,
            )
            if not self._remote_yes(f"[ -f {REMOTE_DAEMOND_STOCK} ]"):
                raise ToolError("备份原版 daemond 失败，未开启独立入口。")

        self.push(hook, REMOTE_BOOT_HOOK, timeout=20)
        self.shell(f"chmod 755 {REMOTE_BOOT_HOOK}", timeout=10)
        self.push(wrapper, REMOTE_DAEMOND + ".new", timeout=20)
        self.shell(
            f"chmod 777 {REMOTE_DAEMOND}.new && mv -f {REMOTE_DAEMOND}.new {REMOTE_DAEMOND}",
            timeout=10,
        )
        self.shell(f"echo 1 > {REMOTE_AUTOSTART}", timeout=10)
        if not self.autostart_enabled():
            raise ToolError("独立入口安装失败，请重试。")
        return True

    def remove_autostart(self) -> bool:
        """Switch the standalone entry off and restore the stock daemond."""
        self.shell(f"rm -f {REMOTE_AUTOSTART}", timeout=10)
        if self._remote_yes(f"[ -f {REMOTE_DAEMOND_STOCK} ]"):
            self.shell(
                f"cp -p {REMOTE_DAEMOND_STOCK} {REMOTE_DAEMOND}.new && "
                f"chmod 777 {REMOTE_DAEMOND}.new && "
                f"mv -f {REMOTE_DAEMOND}.new {REMOTE_DAEMOND} && "
                f"rm -f {REMOTE_DAEMOND_STOCK}",
                timeout=20,
            )
        if self._remote_yes(f"grep -q {AUTOSTART_MARK} {REMOTE_DAEMOND}"):
            raise ToolError("恢复原版 daemond 失败，请重试。")
        return False

    def launch(self, book_id: str = "", debug: bool = False) -> None:
        cmd = f"{REMOTE_READER} --daemon"
        if debug:
            cmd += " --debug"
        if book_id:
            cmd += " " + book_id
        self.shell(cmd, timeout=12)

    def fetch_library(self) -> tuple[list[RemoteBook], str]:
        """Return remote books, plus a small note about reading raw output."""
        out = ""
        try:
            out = self.shell(f"sh {REMOTE_LIST_SCRIPT}", timeout=15)
        except AdbError:
            out = ""
        if "@@PROGRESS@@" not in out:
            # Script missing or failed (older runtime); use the plain shelf file.
            try:
                lib = self.shell(f"cat {REMOTE_LIBRARY}", timeout=10)
            except AdbError:
                lib = ""
            out = lib + "\n@@PROGRESS@@\n"
        lib_part, _, progress_part = out.partition("@@PROGRESS@@")
        progress: dict[str, int] = {}
        for line in progress_part.splitlines():
            parts = line.strip().split("\t")
            if len(parts) >= 2:
                try:
                    progress[parts[0]] = int(parts[1])
                except ValueError:
                    pass
        entries = []
        for raw in parse_library(lib_part):
            chars = raw["chars"]
            pos = progress.get(raw["id"], 0)
            pct = 0
            if chars > 0 and pos > 0:
                pct = min(100, int(round(pos * 100.0 / chars)))
            entries.append(RemoteBook(id=raw["id"], title=raw["title"], author=raw["author"],
                                      chars=chars, bytes=raw["bytes"], progress=pct, raw_pos=pos))
        return entries, ""

    def write_library(self, entries: Iterable[RemoteBook]) -> None:
        content = format_library(entries)
        DATA_DIR.mkdir(parents=True, exist_ok=True)
        fd, tmp_name = tempfile.mkstemp(prefix="library_", suffix=".tsv", dir=str(DATA_DIR))
        try:
            with os.fdopen(fd, "w", encoding="utf-8", newline="\n") as f:
                f.write(content)
            self.push(tmp_name, REMOTE_LIBRARY, timeout=30)
        finally:
            try:
                os.unlink(tmp_name)
            except OSError:
                pass

    def delete_book(self, book_id: str) -> None:
        # IDs are validated before they reach here.
        self.shell(f"rm -f {REMOTE_BOOKS}/{book_id}.txt {REMOTE_BOOKS}/{book_id}.pos", timeout=10)

    def push_local_book(self, store: LocalStore, book: LocalBook) -> None:
        text_path = store.text_path(book.id)
        if not text_path.exists():
            raise ToolError(f"本地文件缺失：{book.title}")
        self.push(text_path, f"{REMOTE_BOOKS}/{book.id}.txt", timeout=60)

    def peek_log(self, lines: int = 12) -> str:
        try:
            return self.shell(f"tail -n {int(lines)} {REMOTE_DIR}/reader.log", timeout=8).strip()
        except AdbError:
            return ""


# ---------------------------------------------------------------------------
# High-level operations shared by the GUI and tests
# ---------------------------------------------------------------------------

def validate_book_id(book_id: str) -> bool:
    return bool(re.fullmatch(r"[A-Za-z0-9_-]{1,64}", book_id or ""))


def push_books(device: Device, store: LocalStore, book_ids: Iterable[str]) -> list[RemoteBook]:
    """Push local books, updating the remote shelf. Returns the refreshed shelf."""
    ids = [b for b in book_ids if validate_book_id(b)]
    if not ids:
        raise ToolError("请先选择要推送的书")
    # Never modify the shelf under a running reader.
    device.stop(ignore_errors=True)
    remote, _ = device.fetch_library()
    by_id = {b.id: b for b in remote}
    pushed: list[RemoteBook] = []
    for book_id in ids:
        local = store.get(book_id)
        if local is None:
            raise ToolError("找不到选中的本地书籍")
        device.push_local_book(store, local)
        entry = RemoteBook(id=local.id, title=local.title, author=local.author,
                           chars=local.chars, bytes=local.bytes,
                           progress=by_id.get(book_id).progress if book_id in by_id else 0,
                           raw_pos=by_id.get(book_id).raw_pos if book_id in by_id else 0)
        by_id[book_id] = entry
        pushed.append(entry)
    # Keep the shelf order: existing remote order, then newly pushed books in
    # the order they were selected.
    ordered: list[RemoteBook] = []
    seen: set[str] = set()
    for b in remote:
        if b.id in by_id:
            ordered.append(by_id[b.id])
            seen.add(b.id)
    for book_id in ids:
        if book_id not in seen:
            ordered.append(by_id[book_id])
            seen.add(book_id)
    # Preserve any remote books that were not part of this push.
    for b in remote:
        if b.id not in seen:
            ordered.append(b)
            seen.add(b.id)
    device.write_library(ordered)
    refreshed, _ = device.fetch_library()
    return refreshed


def remove_remote_books(device: Device, book_ids: Iterable[str]) -> list[RemoteBook]:
    ids = {b for b in book_ids if validate_book_id(b)}
    if not ids:
        raise ToolError("请先选择要移除的书")
    device.stop(ignore_errors=True)
    remote, _ = device.fetch_library()
    remaining = [b for b in remote if b.id not in ids]
    for book_id in ids:
        device.delete_book(book_id)
    device.write_library(remaining)
    refreshed, _ = device.fetch_library()
    return refreshed


def format_chars(n: int) -> str:
    if n <= 0:
        return "—"
    if n >= 10000:
        return f"{n / 10000:.1f} 万"
    return str(n)


def format_progress(book: RemoteBook) -> str:
    if book.chars <= 0:
        return UNREAD
    if book.raw_pos <= 0:
        return UNREAD
    if book.progress >= 100:
        return "已读完"
    return f"已读 {book.progress}%"
