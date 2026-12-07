from pathlib import Path

from app.classify import suggest
from app.extract import classify_doc_type, extract, parse_assessment, parse_einvoice, parse_text_fields

FIX = Path(__file__).parent / "fixtures"


def fields(ex):
    return {f.field: f.value for f in ex.fields}


def test_xrechnung_ubl():
    ex = extract((FIX / "xrechnung.xml").read_bytes(), "application/xml")
    f = fields(ex)
    assert ex.doc_type == "incoming_invoice"
    assert f["invoice_no"] == "RHE-2610-1145"
    assert f["invoice_date"] == "2026-10-24"
    assert int(f["net_cents"]) + int(f["vat_cents"]) == int(f["gross_cents"])
    assert f["supplier_vat_id"].startswith("DE")


def test_xml_entities_are_refused():
    bomb = b'<?xml version="1.0"?><!DOCTYPE x [<!ENTITY a "aaaa"><!ENTITY b "&a;&a;">]><x>&b;</x>'
    assert parse_einvoice(bomb) is None


def test_pdf_invoice_matches_seed_values():
    ex = extract((FIX / "eingangsrechnung.pdf").read_bytes(), "application/pdf")
    f = fields(ex)
    assert ex.doc_type == "incoming_invoice"
    assert f["supplier"] == "Immobilienverwaltung Hansen"
    assert f["invoice_no"] == "IMM-2609-5049"
    assert f["invoice_date"] == "2026-09-09"
    assert f["gross_cents"] == "257727"
    assert f["supplier_vat_id"] == "DE340933513"


def test_outgoing_invoice_detected_by_client_name():
    text = "Bäckerei Hoffmann GmbH\nRechnung Nr. A-1\nRechnungsbetrag 119,00"
    assert classify_doc_type(text, ("Bäckerei Hoffmann GmbH",))[0] == "outgoing_invoice"


def test_text_fields_flag_inconsistent_totals():
    fs = {
        f.field: f
        for f in parse_text_fields("X GmbH\nNettobetrag 100,00 €\nUmsatzsteuer 19 % 19,00 €\nRechnungsbetrag 120,00 €")
    }
    assert fs["gross_cents"].value == "12000"
    assert fs["gross_cents"].confidence < 0.5


def test_assessment_parsing():
    text = (
        "Finanzamt Köln-Mitte\nBescheid für 2025 über Einkommensteuer\nKöln, 14.10.2026\n"
        "Zu versteuerndes Einkommen 58.420,00 €\nFestgesetzte Einkommensteuer 12.034,00 €"
    )
    a = parse_assessment(text)
    assert a == {
        "tax_type": "est",
        "tax_year": 2025,
        "issued_on": "2026-10-14",
        "figures": {"zu_versteuerndes_einkommen": 5842000, "festgesetzte_est": 1203400},
    }


def test_classifier_maps_charts():
    s3 = suggest("SKR03", "Aral Tankstelle Diesel")
    s4 = suggest("SKR04", "Aral Tankstelle Diesel")
    assert s3 is not None and s4 is not None
    assert (s3.account, s4.account, s3.tax_key) == ("4530", "6530", "9")
    fuel = suggest("SKR03", "Kraftstoffkosten Oktober")
    assert fuel is not None and fuel.account == "4530"
    assert suggest("SKR03", "Völlig unbekannt") is None
    rent = suggest("SKR03", "Gewerbemiete Büroräume")
    assert rent is not None and rent.tax_key == "0"
