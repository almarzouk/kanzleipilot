"""Keyword classifier for SKR03/SKR04 expense accounts.

It is deliberately simple and explainable; the Go API applies learned client
rules first, so this only matters for suppliers the client has not booked yet.
"""

from __future__ import annotations

from dataclasses import dataclass

from .embedding import tokenize


@dataclass(frozen=True)
class Account:
    skr03: str
    skr04: str
    name: str
    tax_key: str
    keywords: tuple[str, ...]


ACCOUNTS: tuple[Account, ...] = (
    Account(
        "0480",
        "0670",
        "Geringwertige Wirtschaftsgüter",
        "9",
        ("gwg", "monitor", "laptop", "drucker", "bürostuhl", "hardware"),
    ),
    Account("3100", "5900", "Fremdleistungen", "9", ("fremdleistung", "subunternehmer", "nachunternehmer")),
    Account("3300", "5300", "Wareneingang 7 % Vorsteuer", "8", ("lebensmittel", "backwaren", "mehl")),
    Account("3400", "5400", "Wareneingang 19 % Vorsteuer", "9", ("wareneingang", "großhandel", "material", "ware")),
    Account("4210", "6310", "Miete", "0", ("miete", "büroräume", "gewerbemiete", "pacht")),
    Account("4240", "6325", "Gas, Strom, Wasser", "9", ("strom", "gas", "wasser", "stadtwerke", "energie")),
    Account("4250", "6330", "Reinigung", "9", ("reinigung", "gebäudereinigung", "fensterreinigung")),
    Account(
        "4260",
        "6335",
        "Instandhaltung betrieblicher Räume",
        "9",
        ("handwerker", "renovierung", "instandhaltung", "malerarbeiten"),
    ),
    Account("4360", "6400", "Versicherungen", "0", ("versicherung", "haftpflicht", "police")),
    Account("4380", "6420", "Beiträge", "0", ("beitrag", "kammer", "verband", "ihk", "innung")),
    Account("4520", "6520", "Kfz-Versicherungen", "0", ("kfz-versicherung", "autoversicherung")),
    Account(
        "4530",
        "6530",
        "Laufende Kfz-Betriebskosten",
        "9",
        ("tankstelle", "kraftstoff", "diesel", "benzin", "tanken", "waschanlage"),
    ),
    Account("4540", "6540", "Kfz-Reparaturen", "9", ("werkstatt", "reparatur", "inspektion", "reifen")),
    Account("4600", "6600", "Werbekosten", "9", ("werbung", "anzeige", "flyer", "marketing", "druckerei")),
    Account("4650", "6640", "Bewirtungskosten", "9", ("restaurant", "bewirtung", "gaststätte", "essen")),
    Account("4660", "6650", "Reisekosten Arbeitnehmer", "8", ("hotel", "übernachtung", "bahn", "fahrkarte")),
    Account(
        "4806",
        "6495",
        "Wartungskosten für Hard- und Software",
        "9",
        ("software", "wartung", "cloud", "hosting", "support"),
    ),
    Account("4910", "6800", "Porto", "9", ("porto", "paket", "versand", "kurier")),
    Account("4920", "6805", "Telefon", "9", ("telefon", "mobilfunk", "internet", "dsl", "festnetz")),
    Account("4930", "6815", "Bürobedarf", "9", ("bürobedarf", "papier", "toner", "ordner", "schreibwaren")),
    Account(
        "4940", "6820", "Zeitschriften, Bücher", "8", ("fachliteratur", "zeitschrift", "buch", "verlag", "abonnement")
    ),
    Account("4945", "6821", "Fortbildungskosten", "9", ("seminar", "fortbildung", "schulung", "akademie", "kurs")),
    Account("4950", "6825", "Rechts- und Beratungskosten", "9", ("rechtsanwalt", "beratung", "notar", "gutachten")),
    Account("4964", "6837", "Lizenzen", "9", ("lizenz", "nutzungsrecht")),
    Account("4970", "6855", "Nebenkosten des Geldverkehrs", "0", ("kontoführung", "bankgebühren", "entgelt")),
    Account("4980", "6850", "Sonstiger Betriebsbedarf", "9", ("betriebsbedarf", "werkzeug", "kleinmaterial")),
)

TAX_KEY_BY_RATE = {"19": "9", "7": "8", "0": "0"}


@dataclass
class Suggestion:
    account: str
    tax_key: str
    confidence: float
    reasoning: str
    booking_text: str = ""

    def as_dict(self) -> dict:
        return {
            "account": self.account,
            "tax_key": self.tax_key,
            "confidence": round(self.confidence, 3),
            "reasoning": self.reasoning,
            "booking_text": self.booking_text,
        }


def _folded(words: tuple[str, ...]) -> list[tuple[str, tuple[str, ...]]]:
    return [(w, tuple(tokenize(w))) for w in words]


def _matches(parts: tuple[str, ...], joined: str, toks: list[str]) -> bool:
    """A keyword matches as a whole phrase, or (single long words) as a compound
    prefix, so "kraftstoff" also finds "kraftstoffkosten"."""
    if not parts:
        return False
    if " " + " ".join(parts) + " " in joined:
        return True
    return len(parts) == 1 and len(parts[0]) >= 5 and any(t.startswith(parts[0]) for t in toks)


def suggest(chart: str, text: str, vat_rate: str = "") -> Suggestion | None:
    """Score accounts by keyword hits in supplier + description text."""
    toks = tokenize(text)
    if not toks:
        return None
    joined = " " + " ".join(toks) + " "
    best: tuple[int, Account, list[str]] | None = None
    for acc in ACCOUNTS:
        hits = [w for w, parts in _folded(acc.keywords) if _matches(parts, joined, toks)]
        if not hits:
            continue
        score = len(set(hits))
        if best is None or score > best[0]:
            best = (score, acc, hits)
    if best is None:
        return None
    score, acc, hits = best
    number = acc.skr04 if chart == "SKR04" else acc.skr03
    tax_key = TAX_KEY_BY_RATE.get(vat_rate, acc.tax_key) if acc.tax_key != "0" else "0"
    conf = min(0.55 + 0.12 * score, 0.88)
    return Suggestion(
        account=number,
        tax_key=tax_key,
        confidence=conf,
        reasoning=f"Stichwörter erkannt: {', '.join(sorted(set(hits))[:4])} → {acc.name} ({chart}).",
    )


def valid_account(chart: str, number: str) -> bool:
    return any((a.skr04 if chart == "SKR04" else a.skr03) == number for a in ACCOUNTS)
