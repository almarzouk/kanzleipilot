package seed

// All names, companies, addresses and numbers below are invented for the demo.
// E-mail addresses use the reserved .example TLD; phone numbers use the blocks
// the Bundesnetzagentur keeps free for fiction.

type account struct {
	SKR03, SKR04, Name, Category, TaxKey string
	Keywords                             []string
}

var accounts = []account{
	{"0480", "0670", "Geringwertige Wirtschaftsgüter", "anlage", "9", []string{"gwg", "monitor", "laptop", "drucker", "bürostuhl", "hardware"}},
	{"1000", "1600", "Kasse", "finanz", "0", nil},
	{"1200", "1800", "Bank", "finanz", "0", nil},
	{"1400", "1200", "Forderungen aus Lieferungen und Leistungen", "forderung", "0", nil},
	{"1600", "3300", "Verbindlichkeiten aus Lieferungen und Leistungen", "verbindlichkeit", "0", nil},
	{"3100", "5900", "Fremdleistungen", "wareneinsatz", "9", []string{"fremdleistung", "subunternehmer", "nachunternehmer"}},
	{"3300", "5300", "Wareneingang 7 % Vorsteuer", "wareneinsatz", "0", []string{"lebensmittel", "backwaren", "mehl"}},
	{"3400", "5400", "Wareneingang 19 % Vorsteuer", "wareneinsatz", "0", []string{"wareneingang", "großhandel", "material", "ware"}},
	{"4210", "6310", "Miete (unbewegliche Wirtschaftsgüter)", "raum", "0", []string{"miete", "büroräume", "gewerbemiete", "pacht"}},
	{"4240", "6325", "Gas, Strom, Wasser", "raum", "9", []string{"strom", "gas", "wasser", "stadtwerke", "energie"}},
	{"4250", "6330", "Reinigung", "raum", "9", []string{"reinigung", "gebäudereinigung", "fensterreinigung"}},
	{"4260", "6335", "Instandhaltung betrieblicher Räume", "raum", "9", []string{"handwerker", "renovierung", "instandhaltung", "malerarbeiten"}},
	{"4360", "6400", "Versicherungen", "versicherung", "0", []string{"versicherung", "haftpflicht", "police"}},
	{"4380", "6420", "Beiträge", "versicherung", "0", []string{"beitrag", "kammer", "verband", "ihk", "innung"}},
	{"4500", "6500", "Fahrzeugkosten", "kfz", "9", []string{"fahrzeug", "kfz"}},
	{"4520", "6520", "Kfz-Versicherungen", "kfz", "0", []string{"kfz-versicherung", "autoversicherung"}},
	{"4530", "6530", "Laufende Kfz-Betriebskosten", "kfz", "9", []string{"tankstelle", "kraftstoff", "diesel", "benzin", "tanken", "waschanlage"}},
	{"4540", "6540", "Kfz-Reparaturen", "kfz", "9", []string{"werkstatt", "reparatur", "inspektion", "reifen"}},
	{"4600", "6600", "Werbekosten", "vertrieb", "9", []string{"werbung", "anzeige", "flyer", "marketing", "druckerei"}},
	{"4650", "6640", "Bewirtungskosten", "vertrieb", "9", []string{"restaurant", "bewirtung", "gaststätte", "essen"}},
	{"4660", "6650", "Reisekosten Arbeitnehmer", "reise", "8", []string{"hotel", "übernachtung", "bahn", "fahrkarte"}},
	{"4670", "6670", "Reisekosten Unternehmer", "reise", "8", []string{"reise", "dienstreise"}},
	{"4806", "6495", "Wartungskosten für Hard- und Software", "verwaltung", "9", []string{"software", "wartung", "cloud", "hosting", "support"}},
	{"4900", "6300", "Sonstige betriebliche Aufwendungen", "verwaltung", "9", nil},
	{"4910", "6800", "Porto", "verwaltung", "9", []string{"porto", "paket", "versand", "kurier"}},
	{"4920", "6805", "Telefon", "verwaltung", "9", []string{"telefon", "mobilfunk", "internet", "dsl", "festnetz"}},
	{"4930", "6815", "Bürobedarf", "verwaltung", "9", []string{"bürobedarf", "papier", "toner", "ordner", "schreibwaren"}},
	{"4940", "6820", "Zeitschriften, Bücher", "verwaltung", "8", []string{"fachliteratur", "zeitschrift", "buch", "verlag", "abonnement"}},
	{"4945", "6821", "Fortbildungskosten", "verwaltung", "9", []string{"seminar", "fortbildung", "schulung", "akademie", "kurs"}},
	{"4950", "6825", "Rechts- und Beratungskosten", "verwaltung", "9", []string{"rechtsanwalt", "beratung", "notar", "gutachten"}},
	{"4955", "6830", "Buchführungskosten", "verwaltung", "9", []string{"buchführung", "lohnabrechnung"}},
	{"4964", "6837", "Aufwendungen für die Überlassung von Rechten (Lizenzen)", "verwaltung", "9", []string{"lizenz", "nutzungsrecht"}},
	{"4970", "6855", "Nebenkosten des Geldverkehrs", "finanz", "0", []string{"kontoführung", "bankgebühren", "entgelt"}},
	{"4980", "6850", "Sonstiger Betriebsbedarf", "verwaltung", "9", []string{"betriebsbedarf", "werkzeug", "kleinmaterial"}},
	{"8300", "4300", "Erlöse 7 % USt", "erloes", "0", []string{"erlöse 7"}},
	{"8400", "4400", "Erlöse 19 % USt", "erloes", "0", []string{"erlöse", "ausgangsrechnung", "honorar"}},
}

type taxKey struct {
	Key, Label, Kind string
	Permille         int
}

var taxKeys = []taxKey{
	{"0", "Kein Steuerschlüssel / Automatikkonto", "frei", 0},
	{"2", "Umsatzsteuer 7 %", "umsatzsteuer", 70},
	{"3", "Umsatzsteuer 19 %", "umsatzsteuer", 190},
	{"8", "Vorsteuer 7 %", "vorsteuer", 70},
	{"9", "Vorsteuer 19 %", "vorsteuer", 190},
	{"94", "Steuerschuldnerschaft des Leistungsempfängers (§ 13b UStG) 19 %", "reverse_charge", 190},
}

// supplier is an invented vendor; Account refers to SKR03 (mapped for SKR04).
type supplier struct {
	Name, Street, City, Item, Account, TaxKey string
	VatPermille                               int
	MinCents, MaxCents                        int64
	Monthly                                   bool // recurring invoice
}

var suppliers = []supplier{
	{"Rheintank Energie GmbH", "Industriestraße 14", "50735 Köln", "Kraftstoff Diesel", "4530", "9", 190, 4500, 12500, false},
	{"Netzwerk Kommunikation AG", "Am Funkturm 3", "40549 Düsseldorf", "Mobilfunk und Internet Business", "4920", "9", 190, 3990, 8990, true},
	{"Bürowelt Schreiber KG", "Hohe Straße 88", "50667 Köln", "Bürobedarf: Papier, Toner, Ordner", "4930", "9", 190, 1890, 24900, false},
	{"Stadtwerke Rheinaue GmbH", "Uferweg 1", "53111 Bonn", "Strom Abschlag", "4240", "9", 190, 9500, 34000, true},
	{"Versicherungskontor Weber & Söhne", "Domstraße 9", "50668 Köln", "Betriebshaftpflicht Jahresbeitrag", "4360", "0", 0, 28000, 96000, false},
	{"Kfz-Meisterbetrieb Brandt", "Werkstattweg 22", "51063 Köln", "Inspektion und Reifenwechsel", "4540", "9", 190, 18000, 89000, false},
	{"Werbeagentur Lichtblick GmbH", "Medienpark 5", "50670 Köln", "Flyer und Online-Anzeigen", "4600", "9", 190, 25000, 180000, false},
	{"Hotel am Rheinufer", "Rheinallee 40", "53173 Bonn", "Übernachtung Geschäftsreise", "4660", "8", 70, 8900, 26900, false},
	{"Gaststätte Zur Alten Linde", "Lindenplatz 2", "50674 Köln", "Bewirtung Geschäftspartner", "4650", "9", 190, 4500, 21000, false},
	{"Softwarehaus Nordlicht GmbH", "Hafenstraße 31", "20457 Hamburg", "Cloud-Software Wartung und Support", "4806", "9", 190, 2900, 19900, true},
	{"Fachverlag Recht & Praxis", "Verlagsgasse 7", "80331 München", "Fachzeitschrift Abonnement", "4940", "8", 70, 3500, 14900, false},
	{"Express Kurier Rhein-Ruhr", "Logistikring 12", "44147 Dortmund", "Paketversand", "4910", "9", 190, 890, 6900, false},
	{"Glanzwerk Gebäudereinigung", "Saubere Gasse 4", "50823 Köln", "Büroreinigung monatlich", "4250", "9", 190, 18000, 46000, true},
	{"Kanzlei Krüger Rechtsanwälte", "Appellhofplatz 1", "50667 Köln", "Rechtsberatung Vertragsprüfung", "4950", "9", 190, 35000, 150000, false},
	{"Großhandel Meyer GmbH", "Gewerbegebiet Nord 8", "41460 Neuss", "Wareneingang Material", "3400", "0", 190, 25000, 480000, false},
	{"Akademie West Fortbildung", "Campusweg 2", "44801 Bochum", "Seminar Digitalisierung", "4945", "9", 190, 19000, 79000, false},
	{"Technikmarkt Elektro Plus", "Ringstraße 55", "50672 Köln", "Monitor 27 Zoll", "0480", "9", 190, 18900, 79000, false},
	{"Immobilienverwaltung Hansen", "Ehrenstraße 60", "50672 Köln", "Gewerbemiete Büroräume", "4210", "0", 0, 95000, 260000, true},
	{"Rheinische Kreditbank eG", "Bankplatz 1", "50667 Köln", "Kontoführungsentgelt", "4970", "0", 0, 1290, 4900, true},
	{"Bau & Montage Schulze", "Handwerkerhof 6", "51149 Köln", "Fremdleistung Montage", "3100", "9", 190, 60000, 420000, false},
}

// skr04 maps the SKR03 numbers used here to SKR04.
func skr04(n string) string {
	for _, a := range accounts {
		if a.SKR03 == n {
			return a.SKR04
		}
	}
	return n
}

var firstNames = []string{"Anna", "Lukas", "Sophie", "Jonas", "Marie", "Felix", "Laura", "Maximilian", "Julia", "Paul", "Lena", "Leon",
	"Hannah", "Tim", "Sarah", "Jan", "Katharina", "David", "Lisa", "Niklas", "Johanna", "Moritz", "Clara", "Simon", "Emma", "Tobias",
	"Charlotte", "Florian", "Mia", "Sebastian", "Lea", "Philipp", "Amelie", "Alexander", "Nina", "Daniel", "Carla", "Matthias",
	"Elif", "Can", "Aylin", "Mehmet", "Natalia", "Piotr", "Sofia", "Marco", "Ioana", "Dimitri", "Yara", "Omar"}

var lastNames = []string{"Müller", "Schmidt", "Schneider", "Fischer", "Weber", "Meyer", "Wagner", "Becker", "Schulz", "Hoffmann",
	"Koch", "Richter", "Klein", "Wolf", "Schröder", "Neumann", "Schwarz", "Braun", "Zimmermann", "Krüger", "Hartmann", "Lange",
	"Werner", "Krause", "Lehmann", "Köhler", "Herrmann", "König", "Walter", "Peters", "Kaya", "Yılmaz", "Nowak", "Kowalski",
	"Bauer", "Frank", "Berger", "Winkler", "Roth", "Beck", "Lorenz", "Baumann", "Franke", "Albrecht", "Vogel", "Engel", "Busch"}

type city struct{ Zip, Name, Area string }

var cities = []city{
	{"50667", "Köln", "0221"}, {"50823", "Köln", "0221"}, {"51063", "Köln", "0221"}, {"50937", "Köln", "0221"},
	{"53111", "Bonn", "0228"}, {"53173", "Bonn", "0228"}, {"40210", "Düsseldorf", "0211"}, {"40477", "Düsseldorf", "0211"},
	{"41460", "Neuss", "02131"}, {"51373", "Leverkusen", "0214"}, {"50226", "Frechen", "02234"}, {"53840", "Troisdorf", "02241"},
	{"51465", "Bergisch Gladbach", "02202"}, {"50321", "Brühl", "02232"}, {"52062", "Aachen", "0241"}, {"42103", "Wuppertal", "0202"},
}

var streets = []string{"Hauptstraße", "Bahnhofstraße", "Gartenweg", "Lindenallee", "Schulstraße", "Rosenweg", "Kirchplatz", "Mühlenweg",
	"Rheinstraße", "Bergstraße", "Am Markt", "Friedrichstraße", "Goethestraße", "Schillerstraße", "Ringstraße", "Waldweg"}

type clientKind struct {
	LegalForm, Industry, Suffix, VatPeriod string
	Business                               bool
	Names                                  []string
}

var clientKinds = []clientKind{
	{"GmbH", "Handwerk", "GmbH", "monthly", true, []string{"Elektrotechnik %s", "Sanitär %s", "Dachdeckerei %s", "Tischlerei %s", "Malerbetrieb %s"}},
	{"GmbH", "Gastronomie", "GmbH", "monthly", true, []string{"Café %s", "Restaurant %s", "Brauhaus %s"}},
	{"GmbH", "IT-Dienstleistung", "GmbH", "monthly", true, []string{"%s Software", "%s Digital", "%s IT-Service"}},
	{"UG (haftungsbeschränkt)", "Onlinehandel", "UG (haftungsbeschränkt)", "monthly", true, []string{"%s Versand", "%s Shop", "%s Handel"}},
	{"Einzelunternehmen", "Einzelhandel", "e.K.", "quarterly", true, []string{"Blumen %s", "Buchhandlung %s", "Feinkost %s", "Optik %s"}},
	{"Freiberufler", "Freie Berufe", "", "quarterly", true, []string{"Architekturbüro %s", "Physiotherapie %s", "Übersetzungen %s", "Ingenieurbüro %s", "Fotografie %s"}},
	{"GbR", "Dienstleistung", "GbR", "quarterly", true, []string{"%s & Partner Grafikdesign", "Praxisgemeinschaft %s", "%s Eventservice"}},
	{"GmbH & Co. KG", "Immobilien", "GmbH & Co. KG", "monthly", true, []string{"%s Immobilien", "%s Hausverwaltung"}},
	{"Privatperson", "Privat", "", "yearly", false, []string{"%s"}},
}

var staffTitles = map[string]string{"berater": "Steuerberater/in", "sachbearbeiter": "Steuerfachangestellte/r", "sekretariat": "Kanzleiassistenz"}

type template struct{ Key, Name, Subject, Body string }

var letterTemplates = []template{
	{"objection", "Einspruch gegen Steuerbescheid", "Einspruch gegen den {{steuerart}}-Bescheid {{jahr}} vom {{bescheid_vom}}",
		"An das Finanzamt\n\nSteuernummer: {{steuernummer}}\nSteuerpflichtige/r: {{mandant}}\n\nSehr geehrte Damen und Herren,\n\n" +
			"namens und im Auftrag unserer Mandantschaft legen wir gegen den {{steuerart}}-Bescheid {{jahr}} vom {{bescheid_vom}} Einspruch ein.\n\n" +
			"Begründung:\nDer Bescheid weicht in folgenden Punkten von der eingereichten Erklärung ab:\n{{abweichungen}}\n\n" +
			"Wir beantragen, den Bescheid entsprechend der Erklärung zu ändern und die Vollziehung in Höhe der streitigen Beträge auszusetzen.\n\n" +
			"Mit freundlichen Grüßen\n{{bearbeiter}}\n{{kanzlei}}"},
	{"document_request", "Unterlagen anfordern", "Bitte um Unterlagen – {{mandant}}",
		"Guten Tag,\n\nfür die weitere Bearbeitung benötigen wir noch folgende Unterlagen:\n{{unterlagen}}\n\n" +
			"Bitte laden Sie die Dokumente bis zum {{frist}} im Mandantenportal hoch.\n\nVielen Dank und freundliche Grüße\n{{bearbeiter}}\n{{kanzlei}}"},
	{"client_letter", "Allgemeines Mandantenschreiben", "Information zu Ihren Steuerangelegenheiten",
		"Guten Tag,\n\n{{text}}\n\nBei Rückfragen erreichen Sie uns jederzeit über das Mandantenportal.\n\nFreundliche Grüße\n{{bearbeiter}}\n{{kanzlei}}"},
	{"reminder", "Erinnerung an fehlende Unterlagen", "Erinnerung: Unterlagen fehlen noch",
		"Guten Tag,\n\nwir möchten freundlich daran erinnern, dass uns noch Unterlagen fehlen. Damit wir die Frist am {{frist}} einhalten können, " +
			"laden Sie diese bitte zeitnah im Portal hoch.\n\nFreundliche Grüße\n{{bearbeiter}}\n{{kanzlei}}"},
}

type deadlineTpl struct {
	Key, Name, Rule, Description string
	LeadDays                     int
}

var deadlineTemplates = []deadlineTpl{
	{"ustva_monthly", "Umsatzsteuer-Voranmeldung (monatlich)", "ustva_monthly", "Abgabe bis zum 10. des Folgemonats, mit Dauerfristverlängerung einen Monat später (§ 18 UStG, § 46 UStDV).", 7},
	{"ustva_quarterly", "Umsatzsteuer-Voranmeldung (vierteljährlich)", "ustva_quarterly", "Abgabe bis zum 10. des Folgemonats nach Quartalsende.", 7},
	{"annual_return", "Jahressteuererklärungen", "annual_return", "Für beratene Steuerpflichtige verlängerte Frist nach § 149 Abs. 3 AO.", 30},
	{"annual_accounts", "Jahresabschluss", "annual_accounts", "Erstellung zusammen mit den Jahressteuererklärungen.", 45},
	{"objection", "Einspruchsfrist", "objection", "Ein Monat nach Bekanntgabe (§ 355 AO); Bekanntgabe am vierten Tag nach Aufgabe zur Post (§ 122 Abs. 2 AO).", 7},
}

type note struct{ Title, Body string }

// firmNotes is the office handbook the assistant answers from. Content reflects
// German tax rules as of 2026; it is guidance for the demo, not tax advice.
var firmNotes = []note{
	{"Bewirtungskosten", "Bewirtungskosten aus geschäftlichem Anlass sind zu 70 Prozent als Betriebsausgabe abziehbar (§ 4 Abs. 5 Nr. 2 EStG). " +
		"Die Vorsteuer ist in voller Höhe abziehbar, wenn eine ordnungsgemäße Rechnung vorliegt. Auf dem Beleg müssen Ort, Tag, Teilnehmer und Anlass vermerkt sein. " +
		"Bei Rechnungen über 250 Euro muss der Name des bewirtenden Unternehmens auf der Rechnung stehen. Buchung im SKR03 auf 4650, im SKR04 auf 6640."},
	{"Geringwertige Wirtschaftsgüter", "Abnutzbare bewegliche Wirtschaftsgüter mit Anschaffungskosten bis 800 Euro netto können im Jahr der Anschaffung sofort abgeschrieben werden (§ 6 Abs. 2 EStG). " +
		"Alternativ ist für Güter zwischen 250 und 1.000 Euro ein Sammelposten möglich, der über fünf Jahre aufgelöst wird. Buchung im SKR03 auf 0480, im SKR04 auf 0670."},
	{"Aufbewahrungsfristen", "Seit dem 1. Januar 2025 gilt für Buchungsbelege eine Aufbewahrungsfrist von acht Jahren. Bücher, Jahresabschlüsse und Inventare sind weiterhin zehn Jahre aufzubewahren, " +
		"Handels- und Geschäftsbriefe sechs Jahre (§ 147 AO, § 257 HGB). Die Frist beginnt mit dem Ende des Kalenderjahres, in dem der Beleg entstanden ist. " +
		"Eine Löschung nach Art. 17 DSGVO ist während laufender Aufbewahrungsfristen ausgeschlossen; die Daten werden gesperrt."},
	{"Umsatzsteuer-Voranmeldung und Dauerfristverlängerung", "Die Umsatzsteuer-Voranmeldung ist bis zum 10. Tag nach Ablauf des Voranmeldungszeitraums elektronisch zu übermitteln. " +
		"Mit Dauerfristverlängerung verlängert sich die Frist um einen Monat. Monatszahler müssen dafür eine Sondervorauszahlung von einem Elftel der Vorjahressumme leisten. " +
		"Fällt das Fristende auf einen Samstag, Sonntag oder Feiertag, endet die Frist am nächsten Werktag (§ 108 Abs. 3 AO)."},
	{"Kleinunternehmerregelung ab 2025", "Seit 2025 gilt die Kleinunternehmerregelung (§ 19 UStG), wenn der Gesamtumsatz im Vorjahr 25.000 Euro nicht überstiegen hat und im laufenden Jahr 100.000 Euro nicht übersteigt. " +
		"Wird die Grenze von 100.000 Euro im laufenden Jahr überschritten, entfällt die Regelung ab dem Umsatz, mit dem die Grenze überschritten wird."},
	{"E-Rechnung", "Seit dem 1. Januar 2025 müssen inländische Unternehmen elektronische Rechnungen im Format XRechnung oder ZUGFeRD empfangen und verarbeiten können. " +
		"Die Pflicht zur Ausstellung gilt ab 2027 für Unternehmen mit mehr als 800.000 Euro Vorjahresumsatz und ab 2028 für alle Unternehmen. " +
		"Ein PDF ohne strukturierte Daten gilt nicht als E-Rechnung. KanzleiPilot liest die Felder einer E-Rechnung direkt aus dem XML."},
	{"Einspruchsfrist und Bekanntgabe", "Gegen Steuerbescheide kann innerhalb eines Monats nach Bekanntgabe Einspruch eingelegt werden (§ 355 AO). " +
		"Für Bescheide, die seit 2025 zur Post gegeben werden, gilt der Bescheid am vierten Tag nach Aufgabe zur Post als bekannt gegeben (§ 122 Abs. 2 AO). " +
		"Endet die Frist an einem Wochenende oder Feiertag, verschiebt sie sich auf den nächsten Werktag. Einsprüche verlassen die Kanzlei erst nach Freigabe durch einen Berufsträger."},
	{"Kfz-Kosten und Fahrtenbuch", "Laufende Kfz-Kosten wie Kraftstoff und Wäsche werden im SKR03 auf 4530 (SKR04 6530) gebucht, Reparaturen auf 4540 (SKR04 6540). " +
		"Bei privater Nutzung eines Firmenwagens ist entweder ein ordnungsgemäßes Fahrtenbuch zu führen oder die Ein-Prozent-Regelung anzuwenden; für Elektrofahrzeuge gelten ermäßigte Sätze."},
	{"Reverse Charge nach § 13b UStG", "Bei Bauleistungen an Bauleistende und bei Leistungen ausländischer Unternehmer schuldet der Leistungsempfänger die Umsatzsteuer. " +
		"Die Rechnung enthält dann keine Umsatzsteuer und den Hinweis Steuerschuldnerschaft des Leistungsempfängers. Gebucht wird mit dem Steuerschlüssel 94, sodass Umsatzsteuer und Vorsteuer gleichzeitig entstehen."},
	{"Abgabefristen der Jahreserklärungen", "Für steuerlich beratene Steuerpflichtige endet die Frist für die Erklärungen 2024 am 30. April 2026. " +
		"Ab dem Veranlagungszeitraum 2025 gilt wieder der letzte Tag im Februar des übernächsten Jahres. Nicht beratene Steuerpflichtige müssen bis zum 31. Juli des Folgejahres abgeben."},
}
