"""Field extraction from e-invoices (XRechnung UBL / CII) and PDF text."""

from __future__ import annotations

import io
import re
from dataclasses import dataclass, field
from datetime import date, datetime

from defusedxml import ElementTree
from pypdf import PdfReader


@dataclass
class Field:
    field: str
    value: str
    confidence: float
    source: str


@dataclass
class Extraction:
    doc_type: str = "unknown"
    doc_type_confidence: float = 0.3
    pages: list[tuple[int, str]] = field(default_factory=list)
    fields: list[Field] = field(default_factory=list)
    text: str = ""
    assessment: dict | None = None

    def get(self, name: str) -> str:
        for f in self.fields:
            if f.field == name:
                return f.value
        return ""


# ───── XML e-invoices ─────

UBL = {
    "cbc": "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
    "cac": "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
}
CII = {
    "rsm": "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100",
    "ram": "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100",
    "udt": "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100",
}

MAX_XML_BYTES = 5 << 20


def _cents(amount: str) -> str:
    amount = amount.strip()
    if not re.fullmatch(r"-?\d+(\.\d{1,2})?", amount):
        return ""
    sign = -1 if amount.startswith("-") else 1
    whole, _, frac = amount.lstrip("-").partition(".")
    return str(sign * (int(whole) * 100 + int((frac + "00")[:2])))


def _txt(root, path: str, ns: dict) -> str:
    el = root.find(path, ns)
    return (el.text or "").strip() if el is not None and el.text else ""


def parse_einvoice(data: bytes) -> Extraction | None:
    if len(data) > MAX_XML_BYTES:
        return None
    try:
        # defusedxml blocks entity expansion and external entities (XXE).
        root = ElementTree.fromstring(data)
    except Exception:
        return None
    tag = root.tag
    ex = Extraction(doc_type="incoming_invoice", doc_type_confidence=0.99)

    def add(name: str, value: str) -> None:
        if value:
            ex.fields.append(Field(name, value, 0.99, "xml"))

    if tag.endswith("}Invoice") or tag.endswith("}CreditNote"):
        sup = "cac:AccountingSupplierParty/cac:Party/"
        add(
            "supplier",
            _txt(root, sup + "cac:PartyLegalEntity/cbc:RegistrationName", UBL)
            or _txt(root, sup + "cac:PartyName/cbc:Name", UBL),
        )
        add("supplier_vat_id", _txt(root, sup + "cac:PartyTaxScheme/cbc:CompanyID", UBL))
        add("buyer", _txt(root, "cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationName", UBL))
        add("invoice_no", _txt(root, "cbc:ID", UBL))
        add("invoice_date", _txt(root, "cbc:IssueDate", UBL))
        add("due_date", _txt(root, "cbc:DueDate", UBL))
        add("currency", _txt(root, "cbc:DocumentCurrencyCode", UBL))
        add("net_cents", _cents(_txt(root, "cac:LegalMonetaryTotal/cbc:TaxExclusiveAmount", UBL)))
        add("vat_cents", _cents(_txt(root, "cac:TaxTotal/cbc:TaxAmount", UBL)))
        add("gross_cents", _cents(_txt(root, "cac:LegalMonetaryTotal/cbc:TaxInclusiveAmount", UBL)))
        rate = _txt(root, "cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:Percent", UBL)
        add("vat_rate", rate.split(".")[0] if rate else "")
        add("iban", _txt(root, "cac:PaymentMeans/cac:PayeeFinancialAccount/cbc:ID", UBL))
        items = [(el.text or "").strip() for el in root.findall("cac:InvoiceLine/cac:Item/cbc:Name", UBL)]
        add("description", "; ".join(i for i in items if i)[:300])
    elif tag.endswith("}CrossIndustryInvoice"):
        tr = "rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/"
        st = "rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/"
        add("supplier", _txt(root, tr + "ram:SellerTradeParty/ram:Name", CII))
        add("supplier_vat_id", _txt(root, tr + "ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID", CII))
        add("buyer", _txt(root, tr + "ram:BuyerTradeParty/ram:Name", CII))
        add("invoice_no", _txt(root, "rsm:ExchangedDocument/ram:ID", CII))
        raw = _txt(root, "rsm:ExchangedDocument/ram:IssueDateTime/udt:DateTimeString", CII)
        if re.fullmatch(r"\d{8}", raw):
            add("invoice_date", f"{raw[:4]}-{raw[4:6]}-{raw[6:]}")
        add("currency", _txt(root, st + "ram:InvoiceCurrencyCode", CII))
        sums = st + "ram:SpecifiedTradeSettlementHeaderMonetarySummation/"
        add("net_cents", _cents(_txt(root, sums + "ram:TaxBasisTotalAmount", CII)))
        add("vat_cents", _cents(_txt(root, sums + "ram:TaxTotalAmount", CII)))
        add("gross_cents", _cents(_txt(root, sums + "ram:GrandTotalAmount", CII)))
        rate = _txt(root, st + "ram:ApplicableTradeTax/ram:RateApplicablePercent", CII)
        add("vat_rate", rate.split(".")[0] if rate else "")
        items = [
            (el.text or "").strip()
            for el in root.findall(
                "rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:Name",
                CII,
            )
        ]
        add("description", "; ".join(i for i in items if i)[:300])
    else:
        return None
    ex.text = " ".join(f"{f.field}: {f.value}" for f in ex.fields)
    ex.pages = [(1, ex.text)]
    return ex


# ───── PDF text ─────

MAX_PAGES = 30


def pdf_pages(data: bytes) -> list[tuple[int, str]]:
    reader = PdfReader(io.BytesIO(data))
    pages = []
    for i, page in enumerate(reader.pages[:MAX_PAGES], start=1):
        try:
            pages.append((i, (page.extract_text() or "").strip()))
        except Exception:
            pages.append((i, ""))
    return pages


AMOUNT = r"(-?\d{1,3}(?:\.\d{3})*,\d{2})"
RE_VAT_ID = re.compile(r"\b(DE\s?\d{9})\b")
RE_IBAN = re.compile(r"\b(DE\d{2}(?:\s?\d{4}){4}\s?\d{2})\b")
RE_DATE = re.compile(r"\b(\d{2})\.(\d{2})\.(\d{4})\b")
RE_INVOICE_NO = re.compile(
    r"(?:Rechnungs(?:nummer|-Nr\.?)|Rechnung\s+Nr\.?|Beleg(?:nummer|-Nr\.?))\s*:?\s*([A-Za-z0-9][\w\-/]{2,35})"
)
RE_INVOICE_DATE = re.compile(r"(?:Rechnungsdatum|Belegdatum|Datum|vom)\s*:?\s*(\d{2}\.\d{2}\.\d{4})")
RE_GROSS = re.compile(
    r"(?:Rechnungsbetrag|Gesamtbetrag|Bruttobetrag|Summe brutto|Zu zahlen|Gesamtsumme)\s*:?\s*" + AMOUNT
)
RE_NET = re.compile(r"(?:Nettobetrag|Summe netto|Netto)\s*:?\s*" + AMOUNT)
RE_VAT = re.compile(r"(?:Umsatzsteuer|MwSt\.?|USt\.?)\s*(?:\(steuerfrei\)|(\d{1,2})\s*%)?\s*:?\s*" + AMOUNT)


def _de_cents(s: str) -> str:
    neg = s.startswith("-")
    whole, _, frac = s.lstrip("-").replace(".", "").partition(",")
    v = int(whole) * 100 + int(frac[:2] or 0)
    return str(-v if neg else v)


def _iso(d: str) -> str:
    try:
        return datetime.strptime(d, "%d.%m.%Y").date().isoformat()
    except ValueError:
        return ""


ASSESSMENT_LABELS = {
    "est": {
        "Einkünfte aus Gewerbebetrieb": "einkuenfte_gewerbe",
        "Einkünfte aus selbständiger Arbeit": "einkuenfte_selbststaendig",
        "Einkünfte aus nichtselbständiger Arbeit": "einkuenfte_nichtselbststaendig",
        "Einkünfte aus Vermietung und Verpachtung": "einkuenfte_vermietung",
        "Sonderausgaben": "sonderausgaben",
        "Zu versteuerndes Einkommen": "zu_versteuerndes_einkommen",
        "Festgesetzte Einkommensteuer": "festgesetzte_est",
        "Solidaritätszuschlag": "solidaritaetszuschlag",
        "Kirchensteuer": "kirchensteuer",
    },
    "kst": {
        "Zu versteuerndes Einkommen": "einkommen",
        "Festgesetzte Körperschaftsteuer": "festgesetzte_kst",
        "Solidaritätszuschlag": "solidaritaetszuschlag",
    },
    "gewst": {"Gewerbeertrag": "gewerbeertrag", "Steuermessbetrag": "messbetrag"},
    "ust": {
        "Steuerpflichtige Umsätze 19 %": "umsaetze_19",
        "Steuerpflichtige Umsätze 7 %": "umsaetze_7",
        "Abziehbare Vorsteuer": "vorsteuer",
        "Umsatzsteuer-Zahllast": "zahllast",
    },
}
ASSESSMENT_TITLES = [
    ("Einkommensteuer", "est"),
    ("Körperschaftsteuer", "kst"),
    ("Gewerbesteuermessbetrag", "gewst"),
    ("Gewerbesteuer", "gewst"),
    ("Umsatzsteuer", "ust"),
]


def parse_assessment(text: str) -> dict | None:
    if "Bescheid" not in text:
        return None
    tax_type = next(
        (
            t
            for title, t in ASSESSMENT_TITLES
            if re.search(rf"Bescheid\s+(?:für\s+\d{{4}}\s+)?über\s+(?:die\s+)?{title}|{title}bescheid", text)
        ),
        None,
    )
    if tax_type is None:
        return None
    year = re.search(r"(?:für|Jahr|Veranlagungszeitraum)\s+(20\d{2})", text)
    issued = RE_DATE.search(text)
    figures: dict[str, int] = {}
    for label, key in ASSESSMENT_LABELS[tax_type].items():
        m = re.search(re.escape(label) + r"\s*:?\s*" + AMOUNT, text)
        if m:
            figures[key] = int(_de_cents(m.group(1)))
    if not year or not issued:
        return None
    return {
        "tax_type": tax_type,
        "tax_year": int(year.group(1)),
        "issued_on": f"{issued.group(3)}-{issued.group(2)}-{issued.group(1)}",
        "figures": figures,
    }


DOC_TYPE_HINTS = [
    ("tax_assessment", re.compile(r"\bBescheid\b.*\b(Finanzamt|Steuer)", re.S)),
    ("bank_statement", re.compile(r"Kontoauszug|Kontostand|Alter Saldo|Neuer Saldo", re.I)),
    ("payroll", re.compile(r"Lohnabrechnung|Gehaltsabrechnung|Entgeltabrechnung", re.I)),
    ("contract", re.compile(r"\bVertrag\b|Vertragsparteien|§\s*1\s", re.I)),
    ("receipt", re.compile(r"Kassenbon|Quittung|Bon-Nr|Barzahlung", re.I)),
    ("incoming_invoice", re.compile(r"Rechnung|Invoice", re.I)),
]


def classify_doc_type(text: str, own_names: tuple[str, ...] = ()) -> tuple[str, float]:
    if not text.strip():
        return "unknown", 0.2
    for dt, rx in DOC_TYPE_HINTS:
        if rx.search(text):
            if (
                dt == "incoming_invoice"
                and own_names
                and any(n and text.lstrip().lower().startswith(n.lower()) for n in own_names)
            ):
                return "outgoing_invoice", 0.7
            return dt, 0.85 if dt != "contract" else 0.6
    return "other", 0.4


def parse_text_fields(text: str) -> list[Field]:
    out: list[Field] = []
    flat = re.sub(r"[ \t]+", " ", text)
    lines = [ln.strip() for ln in flat.splitlines() if ln.strip()]
    if lines:
        out.append(Field("supplier", lines[0].rstrip(",.")[:120], 0.7, "pdf_text"))
    if m := RE_VAT_ID.search(flat):
        out.append(Field("supplier_vat_id", m.group(1).replace(" ", ""), 0.9, "pdf_text"))
    if m := RE_IBAN.search(flat):
        out.append(Field("iban", m.group(1).replace(" ", ""), 0.85, "pdf_text"))
    if m := RE_INVOICE_NO.search(flat):
        out.append(Field("invoice_no", m.group(1).rstrip(".,"), 0.85, "pdf_text"))
    d = ""
    if m := RE_INVOICE_DATE.search(flat):
        d = _iso(m.group(1))
    elif m := RE_DATE.search(flat):
        d = _iso(m.group(0))
    if d:
        out.append(Field("invoice_date", d, 0.85 if RE_INVOICE_DATE.search(flat) else 0.5, "pdf_text"))
    gross = RE_GROSS.search(flat)
    net = RE_NET.search(flat)
    vat = RE_VAT.search(flat)
    if gross:
        out.append(Field("gross_cents", _de_cents(gross.group(1)), 0.9, "pdf_text"))
    if net:
        out.append(Field("net_cents", _de_cents(net.group(1)), 0.85, "pdf_text"))
    if vat:
        out.append(Field("vat_cents", _de_cents(vat.group(2)), 0.85, "pdf_text"))
        rate = vat.group(1) or ("0" if "steuerfrei" in vat.group(0) else "")
        if rate in ("0", "7", "19"):
            out.append(Field("vat_rate", rate, 0.85, "pdf_text"))
    # Consistency check lowers confidence when net + vat != gross.
    vals = {f.field: f for f in out}
    keys = ("net_cents", "vat_cents", "gross_cents")
    if all(k in vals for k in keys) and int(vals[keys[0]].value) + int(vals[keys[1]].value) != int(vals[keys[2]].value):
        for k in keys:
            vals[k].confidence = 0.4
    item = re.search(r"Leistung(?:\s+Betrag)?\s*\n?\s*(.+?)\s+" + AMOUNT, text)
    if item:
        out.append(Field("description", item.group(1).strip()[:300], 0.6, "pdf_text"))
    elif m := re.search(r"Leistung:\s*([^.\n]+)", flat):
        out.append(Field("description", m.group(1).strip()[:300], 0.6, "pdf_text"))
    return out


def extract(data: bytes, mime: str, client_name: str = "") -> Extraction:
    if mime in ("application/xml", "text/xml"):
        ex = parse_einvoice(data)
        if ex and client_name and ex.get("supplier").lower() == client_name.lower():
            ex.doc_type = "outgoing_invoice"
        return ex if ex else Extraction(doc_type="other", doc_type_confidence=0.3)
    if mime == "application/pdf":
        pages = pdf_pages(data)
        text = "\n".join(t for _, t in pages)
        ex = Extraction(pages=pages, text=text)
        ex.doc_type, ex.doc_type_confidence = classify_doc_type(text, (client_name,) if client_name else ())
        if ex.doc_type == "tax_assessment":
            ex.assessment = parse_assessment(text)
        elif ex.doc_type in ("incoming_invoice", "outgoing_invoice", "receipt"):
            ex.fields = parse_text_fields(text)
        return ex
    # Images: no local OCR; the LLM path (if allowed) may still read them.
    return Extraction(doc_type="unknown", doc_type_confidence=0.1)


def today() -> date:
    return date.today()
