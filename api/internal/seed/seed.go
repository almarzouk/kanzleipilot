// Package seed fills the database with a realistic, entirely invented German
// tax office: one firm, staff in every role, 120 clients with portal logins,
// about 1,500 documents that run through the real processing pipeline, and
// everything that hangs off them. It also implements the nightly demo reset.
package seed

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/auth"
	"github.com/almarzouk/kanzleipilot/api/internal/domain"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

type Options struct {
	// Password for the non-demo accounts (owner, staff, portal users). When
	// empty a random one is used, so those accounts cannot be signed into.
	Password string
	Clients  int
	Now      time.Time
	Log      *slog.Logger
}

type Result struct {
	Users, Clients, Documents, Bookings, Exports int
	Took                                         time.Duration
}

type staff struct {
	ID   uuid.UUID
	Role access.Role
	Name string
}

type clientRec struct {
	ID       uuid.UUID
	No       int32
	Name     string
	Street   string
	City     string // "50667 Köln"
	Chart    string
	Business bool
	Kind     clientKind
	Clerk    staff
	Advisor  staff
	Portal   uuid.UUID
	Supplier []supplier
}

type seeder struct {
	svc     *service.Service
	g       *gen
	opt     Options
	log     *slog.Logger
	firm    uuid.UUID
	now     time.Time
	today   time.Time
	staff   []staff
	owner   staff
	demo    map[access.Role]staff
	clients []*clientRec
	res     Result
}

// Run wipes all firm data and seeds the demo office.
func Run(ctx context.Context, base *service.Service, opt Options) (*Result, error) {
	start := time.Now()
	svc := *base
	svc.AI = nil // the seed never calls a model
	if opt.Clients <= 0 {
		opt.Clients = 120
	}
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	if opt.Log == nil {
		opt.Log = slog.Default()
	}
	loc := base.Cfg.Location
	s := &seeder{svc: &svc, g: newGen(20260401), opt: opt, log: opt.Log, now: opt.Now.In(loc), demo: map[access.Role]staff{}}
	s.today = time.Date(s.now.Year(), s.now.Month(), s.now.Day(), 0, 0, 0, 0, time.UTC)
	steps := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"reset", s.reset}, {"reference", s.reference}, {"firm", s.firmAndStaff}, {"clients", s.clientsAndPortal},
		{"deadlines", s.deadlines}, {"documents", s.documents}, {"exports", s.exports}, {"assessments", s.assessments},
		{"requests", s.requestsMessagesTasks}, {"time", s.timeAndFees}, {"knowledge", s.knowledge}, {"finish", s.finish},
	}
	// Pause the worker queue for the whole run (see ClaimJob).
	lockConn, err := s.svc.Store.Pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("seed: acquire lock connection: %w", err)
	}
	defer lockConn.Release()
	if _, err := lockConn.Exec(ctx, "SELECT pg_advisory_lock(7316001)"); err != nil {
		return nil, fmt.Errorf("seed: pause queue: %w", err)
	}
	defer func() {
		_, _ = lockConn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock(7316001)")
	}()
	for _, st := range steps {
		t := time.Now()
		if err := st.fn(ctx); err != nil {
			return nil, fmt.Errorf("seed %s: %w", st.name, err)
		}
		s.log.Info("seed step", "step", st.name, "ms", time.Since(t).Milliseconds())
	}
	s.res.Took = time.Since(start)
	return &s.res, nil
}

func (s *seeder) exec(ctx context.Context, sql string, args ...any) error {
	_, err := s.svc.Store.Pool.Exec(ctx, sql, args...)
	return err
}

func (s *seeder) p(st staff) access.Principal {
	return access.Principal{UserID: st.ID, FirmID: s.firm, Role: st.Role}
}

func (s *seeder) portal(c *clientRec) access.Principal {
	id := c.ID
	return access.Principal{UserID: c.Portal, FirmID: s.firm, Role: access.Mandant, ClientID: &id}
}

// at makes the service believe it is the given moment (dates on invoices,
// export headers); database timestamps are corrected in finish.
func (s *seeder) at(t time.Time) { s.svc.Now = func() time.Time { return t } }

func (s *seeder) reset(ctx context.Context) error {
	if err := s.exec(ctx, `TRUNCATE firms, chart_of_accounts, tax_keys, login_attempts RESTART IDENTITY CASCADE`); err != nil {
		return err
	}
	root := s.svc.Files.Root()
	for _, d := range []string{"documents", "exports"} {
		if err := os.RemoveAll(filepath.Join(root, d)); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) reference(ctx context.Context) error {
	if err := s.exec(ctx, `INSERT INTO chart_of_accounts (key, name) VALUES ('SKR03','DATEV SKR 03 (Prozessgliederung)'), ('SKR04','DATEV SKR 04 (Abschlussgliederung)')`); err != nil {
		return err
	}
	for _, t := range taxKeys {
		if err := s.exec(ctx, `INSERT INTO tax_keys (key, label, rate_permille, kind) VALUES ($1,$2,$3,$4)`, t.Key, t.Label, t.Permille, t.Kind); err != nil {
			return err
		}
	}
	for _, a := range accounts {
		kw := a.Keywords
		if kw == nil {
			kw = []string{}
		}
		for _, chart := range []string{"SKR03", "SKR04"} {
			num := a.SKR03
			if chart == "SKR04" {
				num = a.SKR04
			}
			if err := s.exec(ctx, `INSERT INTO accounts (chart, number, name, category, keywords, default_tax_key) VALUES ($1,$2,$3,$4,$5,$6)`,
				chart, num, a.Name, a.Category, kw, a.TaxKey); err != nil {
				return err
			}
		}
	}
	return nil
}

func randomPassword() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (s *seeder) insertUser(ctx context.Context, role access.Role, email, first, last, title, hash string, demo bool) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.svc.Store.Pool.QueryRow(ctx, `INSERT INTO users (firm_id, role, email, password_hash, first_name, last_name, title, phone, is_demo, last_login_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		s.firm, string(role), email, hash, first, last, title, s.g.phone("0221"), demo, s.now.Add(-time.Duration(s.g.intn(240))*time.Hour)).Scan(&id)
	s.res.Users++
	return id, err
}

func (s *seeder) firmAndStaff(ctx context.Context) error {
	err := s.svc.Store.Pool.QueryRow(ctx, `INSERT INTO firms (name, legal_form, street, zip, city, email, phone, chamber, vat_id, datev_consultant_no, default_chart)
		VALUES ('Lindner & Partner Steuerberater mbB', 'Partnerschaftsgesellschaft mbB', 'Hohenzollernring 72', '50672', 'Köln',
		'kanzlei@lindner-partner.example', '0221 4710100', 'Steuerberaterkammer Köln', $1, 29871, 'SKR03') RETURNING id`, s.g.vatID()).Scan(&s.firm)
	if err != nil {
		return err
	}
	// The upload limit is lifted while seeding and restored in finish.
	if err := s.exec(ctx, `INSERT INTO firm_settings (firm_id, llm_daily_budget_cents, auto_processing_enabled, daily_upload_limit, hourly_rate_cents)
		VALUES ($1, 200, true, 1000000, 9500)`, s.firm); err != nil {
		return err
	}
	for _, t := range letterTemplates {
		if err := s.exec(ctx, `INSERT INTO letter_templates (firm_id, key, name, subject, body) VALUES ($1,$2,$3,$4,$5)`, s.firm, t.Key, t.Name, t.Subject, t.Body); err != nil {
			return err
		}
	}
	for _, t := range deadlineTemplates {
		if err := s.exec(ctx, `INSERT INTO deadline_templates (firm_id, key, name, rule, description, lead_days) VALUES ($1,$2,$3,$4,$5,$6)`,
			s.firm, t.Key, t.Name, t.Rule, t.Description, t.LeadDays); err != nil {
			return err
		}
	}
	pw := s.opt.Password
	if pw == "" {
		pw = randomPassword()
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	type person struct {
		role        access.Role
		first, last string
		title       string
	}
	people := []person{
		{access.Berater, "Katrin", "Lindner", "Dr."}, {access.Berater, "Michael", "Brandt", ""}, {access.Berater, "Aylin", "Demir", ""}, {access.Berater, "Thomas", "Vogt", ""},
		{access.Sekretariat, "Petra", "Schulte", ""}, {access.Sekretariat, "Lena", "Hartung", ""}, {access.Sekretariat, "Marco", "Esposito", ""},
	}
	used := map[string]bool{"Lindner": true, "Brandt": true, "Demir": true, "Vogt": true, "Schulte": true, "Hartung": true, "Esposito": true}
	for len(people) < 17 {
		first, last := pick(s.g, firstNames), pick(s.g, lastNames)
		if used[last] {
			continue
		}
		used[last] = true
		people = append(people, person{access.Sachbearbeiter, first, last, ""})
	}
	for i, pp := range people {
		email := slug(pp.first) + "." + slug(pp.last) + "@lindner-partner.example"
		title := strings.TrimSpace(pp.title + " " + staffTitles[string(pp.role)])
		id, err := s.insertUser(ctx, pp.role, email, pp.first, pp.last, title, hash, false)
		if err != nil {
			return err
		}
		st := staff{ID: id, Role: pp.role, Name: pp.first + " " + pp.last}
		s.staff = append(s.staff, st)
		if i == 0 {
			s.owner = st
		}
	}
	// Demo accounts: read-only, signed in through /auth/demo only (no usable password).
	demos := []person{{access.Berater, "Daniela", "Wolf", ""}, {access.Sachbearbeiter, "Jonas", "Keller", ""}, {access.Sekretariat, "Mira", "Sommer", ""}}
	for _, d := range demos {
		email := "demo." + string(d.role) + "@lindner-partner.example"
		id, err := s.insertUser(ctx, d.role, email, d.first, d.last, staffTitles[string(d.role)], "!", true)
		if err != nil {
			return err
		}
		st := staff{ID: id, Role: d.role, Name: d.first + " " + d.last}
		s.demo[d.role] = st
	}
	return nil
}

func (s *seeder) byRole(r access.Role) []staff {
	var out []staff
	for _, st := range s.staff {
		if st.Role == r {
			out = append(out, st)
		}
	}
	return out
}

func (s *seeder) clientsAndPortal(ctx context.Context) error {
	berater, clerks := s.byRole(access.Berater), s.byRole(access.Sachbearbeiter)
	pw := s.opt.Password
	if pw == "" {
		pw = randomPassword()
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	usedNames, usedEmails := map[string]bool{}, map[string]bool{}
	weights := []int{22, 10, 12, 8, 14, 14, 8, 6, 26} // per clientKinds, sums to 120
	var kinds []clientKind
	for i, w := range weights {
		for j := 0; j < w; j++ {
			kinds = append(kinds, clientKinds[i])
		}
	}
	for i := 0; i < s.opt.Clients; i++ {
		kind := kinds[(i*7+3)%len(kinds)]
		c := &clientRec{Kind: kind, Business: kind.Business, No: int32(10001 + i), Chart: "SKR03"}
		if s.g.chance(0.25) && kind.Business {
			c.Chart = "SKR04"
		}
		ct := pick(s.g, cities)
		c.Street = fmt.Sprintf("%s %d", pick(s.g, streets), 1+s.g.intn(120))
		c.City = ct.Zip + " " + ct.Name
		var person [2]string
		for {
			person = [2]string{pick(s.g, firstNames), pick(s.g, lastNames)}
			if i == 0 {
				kind = clientKinds[0]
				c.Kind, c.Business, c.Chart = kind, true, "SKR03"
				c.Name, person = "Bäckerei Hoffmann GmbH", [2]string{"Tobias", "Hoffmann"}
				kind.Industry = "Lebensmittelhandwerk"
			} else if kind.LegalForm == "Privatperson" {
				c.Name = person[0] + " " + person[1]
			} else {
				c.Name = strings.TrimSpace(fmt.Sprintf(pick(s.g, kind.Names), person[1]) + " " + kind.Suffix)
			}
			if !usedNames[c.Name] {
				break
			}
		}
		usedNames[c.Name] = true
		// Assignment: the demo clerk handles every eighth client, the demo advisor is responsible for every sixth.
		c.Clerk = clerks[i%len(clerks)]
		if i%8 == 0 {
			c.Clerk = s.demo[access.Sachbearbeiter]
		}
		c.Advisor = berater[i%len(berater)]
		if i%6 == 0 {
			c.Advisor = s.demo[access.Berater]
		}
		vat, vatPeriod, ext := "", kind.VatPeriod, false
		if kind.Business && kind.LegalForm != "Freiberufler" || s.g.chance(0.3) && kind.Business {
			vat = s.g.vatID()
		}
		if vatPeriod == "monthly" && s.g.chance(0.6) {
			ext = true
		}
		status := "active"
		if s.g.chance(0.04) {
			status = "onboarding"
		}
		domainPart := slug(c.Name)
		if len(domainPart) > 40 {
			domainPart = domainPart[:40]
		}
		email := "info@" + domainPart + ".example"
		if !kind.Business {
			email = slug(person[0]) + "." + slug(person[1]) + "@privat.example"
		}
		notes := ""
		if i == 0 {
			notes = "Filialbäckerei mit drei Standorten. Belege kommen überwiegend per App, Lieferanten als E-Rechnung."
		}
		err := s.svc.Store.Pool.QueryRow(ctx, `INSERT INTO clients (firm_id, client_no, name, legal_form, industry, street, zip, city, email, phone, tax_number,
			vat_id, iban, chart, vat_period, permanent_extension, status, responsible_id, notes, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20) RETURNING id`,
			s.firm, c.No, c.Name, kind.LegalForm, kind.Industry, c.Street, ct.Zip, ct.Name, email, s.g.phone(ct.Area), s.g.taxNumber(),
			vat, s.g.iban(), c.Chart, vatPeriod, ext, status, c.Advisor.ID, notes, s.now.AddDate(-1-s.g.intn(6), -s.g.intn(12), 0)).Scan(&c.ID)
		if err != nil {
			return fmt.Errorf("client %s: %w", c.Name, err)
		}
		if err := s.exec(ctx, `INSERT INTO client_assignments (client_id, user_id, role) VALUES ($1,$2,'bearbeitung'), ($1,$3,'leitung')`, c.ID, c.Clerk.ID, c.Advisor.ID); err != nil {
			return err
		}
		if i%5 == 1 { // a deputy for some clients
			dep := clerks[(i+3)%len(clerks)]
			if dep.ID != c.Clerk.ID {
				if err := s.exec(ctx, `INSERT INTO client_assignments (client_id, user_id, role) VALUES ($1,$2,'vertretung')`, c.ID, dep.ID); err != nil {
					return err
				}
			}
		}
		// Portal login for the client's contact person.
		pemail := slug(person[0]) + "." + slug(person[1]) + "@" + domainPart + ".example"
		if !kind.Business {
			pemail = slug(person[0]) + "." + slug(person[1]) + "@privat.example"
		}
		if usedEmails[pemail] {
			pemail = fmt.Sprintf("%s.%s.%d@privat.example", slug(person[0]), slug(person[1]), c.No)
		}
		usedEmails[pemail] = true
		portalHash, demo := hash, false
		if i == 0 {
			pemail, portalHash, demo = "demo.mandant@lindner-partner.example", "!", true
		}
		pid, err := s.insertUser(ctx, access.Mandant, pemail, person[0], person[1], "", portalHash, demo)
		if err != nil {
			return err
		}
		c.Portal = pid
		if err := s.exec(ctx, `INSERT INTO client_users (client_id, user_id, is_primary) VALUES ($1,$2,true)`, c.ID, pid); err != nil {
			return err
		}
		if kind.Business {
			if err := s.exec(ctx, `INSERT INTO client_contacts (client_id, name, function, email, phone) VALUES ($1,$2,$3,$4,$5)`,
				c.ID, person[0]+" "+person[1], map[bool]string{true: "Geschäftsführung", false: "Inhaber/in"}[strings.Contains(kind.LegalForm, "GmbH") || kind.LegalForm == "UG (haftungsbeschränkt)"],
				pemail, s.g.phone(ct.Area)); err != nil {
				return err
			}
			if s.g.chance(0.5) {
				if err := s.exec(ctx, `INSERT INTO client_contacts (client_id, name, function, email, phone) VALUES ($1,$2,'Buchhaltung',$3,$4)`,
					c.ID, pick(s.g, firstNames)+" "+pick(s.g, lastNames), "buchhaltung@"+domainPart+".example", s.g.phone(ct.Area)); err != nil {
					return err
				}
			}
		}
		if err := s.engagementsAndYears(ctx, c); err != nil {
			return err
		}
		// Each client buys from a stable set of suppliers.
		perm := s.g.r.Perm(len(suppliers))
		n := 4 + s.g.intn(4)
		if !kind.Business {
			n = 0
		}
		for _, k := range perm[:n] {
			c.Supplier = append(c.Supplier, suppliers[k])
		}
		s.clients = append(s.clients, c)
		s.res.Clients++
	}
	return nil
}

func (s *seeder) engagementsAndYears(ctx context.Context, c *clientRec) error {
	start := time.Date(2019+s.g.intn(6), time.Month(1+s.g.intn(12)), 1, 0, 0, 0, 0, time.UTC)
	kinds := []string{"est"}
	fees := map[string]int{"est": 0, "fibu": 18000 + s.g.intn(30)*1000, "ust": 6000, "jahresabschluss": 0, "lohn": 9500}
	if c.Business {
		kinds = []string{"fibu", "ust", "jahresabschluss"}
		if s.g.chance(0.4) {
			kinds = append(kinds, "lohn")
		}
	}
	for _, k := range kinds {
		if err := s.exec(ctx, `INSERT INTO engagements (client_id, kind, starts_on, monthly_fee_cents) VALUES ($1,$2,$3,$4)`, c.ID, k, start, fees[k]); err != nil {
			return err
		}
	}
	for _, y := range []int{2024, 2025, 2026} {
		status, declared := "open", map[string]int64{}
		var filed *time.Time
		switch y {
		case 2024:
			status = "filed"
			d := time.Date(2025, time.Month(5+s.g.intn(6)), 1+s.g.intn(27), 0, 0, 0, 0, time.UTC)
			filed = &d
			declared = s.declared(c)
		case 2025:
			status = "in_progress"
		}
		b, _ := json.Marshal(declared)
		if err := s.exec(ctx, `INSERT INTO tax_years (client_id, year, status, declared, filed_at) VALUES ($1,$2,$3,$4,$5)`, c.ID, y, status, b, filed); err != nil {
			return err
		}
	}
	return nil
}

// declared returns plausible figures of the filed 2024 returns, in cents.
func (s *seeder) declared(c *clientRec) map[string]int64 {
	r := func(a, b int64) int64 { return s.g.between(a, b) * 100 }
	m := map[string]int64{}
	switch c.Kind.LegalForm {
	case "GmbH", "UG (haftungsbeschränkt)", "GmbH & Co. KG":
		inc := r(40000, 380000)
		m["einkommen"] = inc
		m["festgesetzte_kst"] = inc * 15 / 100
		m["solidaritaetszuschlag"] = m["festgesetzte_kst"] * 55 / 1000
		m["gewerbeertrag"] = inc
		m["messbetrag"] = inc * 35 / 1000
	default:
		if c.Kind.LegalForm == "Freiberufler" {
			m["einkuenfte_selbststaendig"] = r(38000, 160000)
		} else if c.Business {
			m["einkuenfte_gewerbe"] = r(25000, 140000)
		} else {
			m["einkuenfte_nichtselbststaendig"] = r(32000, 95000)
			if s.g.chance(0.35) {
				m["einkuenfte_vermietung"] = r(3000, 24000)
			}
		}
		total := int64(0)
		for _, v := range m {
			total += v
		}
		m["sonderausgaben"] = r(2000, 9000)
		zve := total - m["sonderausgaben"]
		m["zu_versteuerndes_einkommen"] = zve
		m["festgesetzte_est"] = zve * (18 + s.g.between(0, 14)) / 100
		if m["festgesetzte_est"] > 1_900_000 {
			m["solidaritaetszuschlag"] = m["festgesetzte_est"] * 55 / 1000
		}
		if s.g.chance(0.5) {
			m["kirchensteuer"] = m["festgesetzte_est"] * 9 / 100
		}
	}
	if c.Business {
		u := r(80000, 900000)
		m["umsaetze_19"] = u
		m["vorsteuer"] = u * 19 / 100 * int64(30+s.g.intn(30)) / 100
		m["zahllast"] = u*19/100 - m["vorsteuer"]
	}
	return m
}

func (s *seeder) deadlines(ctx context.Context) error {
	years := []int{s.today.Year()}
	if s.today.Month() >= time.November {
		years = append(years, s.today.Year()+1)
	}
	for _, c := range s.clients {
		for _, y := range years {
			if _, err := s.svc.GenerateDeadlines(ctx, s.p(c.Advisor), c.ID, y); err != nil {
				return err
			}
		}
		// The clerk works the monthly returns.
		if err := s.exec(ctx, `UPDATE deadlines SET assignee_id = $2 WHERE client_id = $1 AND title LIKE 'UStVA%'`, c.ID, c.Clerk.ID); err != nil {
			return err
		}
	}
	// Past deadlines were met, a few slipped.
	return s.exec(ctx, `UPDATE deadlines SET status = CASE WHEN random() < 0.03 THEN 'missed' ELSE 'done' END,
		done_at = CASE WHEN status = 'open' THEN (due_on - (1 + floor(random()*5))::int)::timestamptz + interval '10 hours' END
		WHERE firm_id = $1 AND due_on < $2`, s.firm, s.today)
}

func monthStart(t time.Time, back int) time.Time {
	return time.Date(t.Year(), t.Month()-time.Month(back), 1, 0, 0, 0, 0, time.UTC)
}

type plannedDoc struct {
	inv      invoice
	sup      supplier
	outgoing bool
	xml      bool
}

func (s *seeder) planDocs(c *clientRec) []plannedDoc {
	var out []plannedDoc
	seq := 1000 + s.g.intn(8000)
	for back := 3; back >= 0; back-- {
		ms := monthStart(s.today, back)
		last := ms.AddDate(0, 1, -1)
		if back == 0 {
			// Invoices arrive a day or more after their date; none dated today.
			last = s.today.AddDate(0, 0, -1)
			if last.Before(ms) {
				continue
			}
		}
		days := int(last.Sub(ms).Hours()/24) + 1
		for _, sup := range c.Supplier {
			if !sup.Monthly && !s.g.chance(0.45) {
				continue
			}
			d := ms.AddDate(0, 0, s.g.intn(days))
			net := s.g.between(sup.MinCents, sup.MaxCents)
			vat := net * int64(sup.VatPermille) / 1000
			if sup.TaxKey == "0" && sup.Account != "3400" {
				vat = 0
			}
			out = append(out, plannedDoc{sup: sup, xml: s.g.chance(0.22), inv: invoice{
				SupplierName: sup.Name, SupplierStreet: sup.Street, SupplierCity: sup.City, SupplierVat: s.vatFor(sup.Name),
				BuyerName: c.Name, BuyerStreet: c.Street, BuyerCity: c.City,
				No:   fmt.Sprintf("%s-%d%02d-%04d", strings.ToUpper(slug(sup.Name)[:3]), d.Year()%100, int(d.Month()), s.g.intn(10000)),
				Date: d, Item: sup.Item, VatPermille: map[bool]int{true: 0, false: sup.VatPermille}[vat == 0], Net: net, Vat: vat, Gross: net + vat}})
		}
		if c.Business && c.Kind.LegalForm != "GmbH & Co. KG" {
			for k := 0; k < 1+s.g.intn(3); k++ {
				d := ms.AddDate(0, 0, s.g.intn(days))
				net := s.g.between(40000, 650000)
				vat := net * 19 / 100
				seq++
				buyer := pick(s.g, lastNames) + " " + pick(s.g, []string{"GmbH", "KG", "e.K.", "AG"})
				out = append(out, plannedDoc{outgoing: true, inv: invoice{
					SupplierName: c.Name, SupplierStreet: c.Street, SupplierCity: c.City, SupplierVat: s.vatFor(c.Name),
					BuyerName: buyer, BuyerStreet: pick(s.g, streets) + " " + fmt.Sprint(1+s.g.intn(90)), BuyerCity: pick(s.g, cities).Zip + " " + pick(s.g, cities).Name,
					No: fmt.Sprintf("RE-%d-%04d", d.Year(), seq), Date: d, Item: "Leistungen gemäß Auftrag", VatPermille: 190, Net: net, Vat: vat, Gross: net + vat}})
			}
		}
	}
	return out
}

var vatCache = map[string]string{}

func (s *seeder) vatFor(name string) string {
	if v, ok := vatCache[name]; ok {
		return v
	}
	v := s.g.vatID()
	vatCache[name] = v
	return v
}

func (s *seeder) documents(ctx context.Context) error {
	secretaries := s.byRole(access.Sekretariat)
	curMonth := monthStart(s.today, 0)
	for ci, c := range s.clients {
		plan := s.planDocs(c)
		for _, d := range plan {
			uploader := s.portal(c)
			if s.g.chance(0.3) {
				uploader = s.p(secretaries[ci%len(secretaries)])
			}
			var data []byte
			name := strings.ReplaceAll(d.inv.No, "/", "-")
			if d.xml {
				data, name = xrechnungUBL(d.inv), name+".xml"
			} else {
				data, name = invoicePDF(d.inv), name+".pdf"
			}
			uploadAt := d.inv.Date.Add(time.Duration(24+s.g.intn(96)) * time.Hour)
			if uploadAt.After(s.now) {
				// Spread recent invoices between their date and now instead of
				// piling them into the last hours (a spike on the dashboard).
				span := int(s.now.Sub(d.inv.Date) / time.Minute)
				uploadAt = d.inv.Date.Add(time.Duration(s.g.intn(max(span, 1))) * time.Minute)
				if uploadAt.After(s.now) {
					uploadAt = s.now.Add(-time.Hour)
				}
			}
			s.at(uploadAt)
			ty := int32(d.inv.Date.Year())
			docs, err := s.svc.Upload(ctx, uploader, service.UploadInput{ClientID: c.ID, TaxYear: &ty, Channel: pick(s.g, []string{"portal", "camera"}),
				Files: []service.UploadFile{{Name: name, Data: bytes.NewReader(data), Size: int64(len(data))}}})
			if err != nil {
				return fmt.Errorf("upload %s: %w", name, err)
			}
			doc := docs[0]
			s.res.Documents++
			// A handful stay in the queue so the dashboard shows live processing.
			if d.inv.Date.After(s.today.AddDate(0, 0, -2)) && s.g.chance(0.5) {
				continue
			}
			// Claim exactly this document's job (others stay queued on purpose).
			var jobID uuid.UUID
			if err := s.svc.Store.Pool.QueryRow(ctx, `UPDATE extraction_jobs SET status = 'running', attempts = 1, worker = 'seed', started_at = now(),
				locked_until = now() + interval '5 minutes' WHERE document_id = $1 AND status = 'queued' RETURNING id`, doc.ID).Scan(&jobID); err != nil {
				return fmt.Errorf("claim job for %s: %w", doc.ID, err)
			}
			if s.g.chance(0.006) {
				if err := s.svc.IngestJobResult(ctx, jobID, service.JobResult{Error: "Seite nicht lesbar (Auflösung zu gering)"}); err != nil {
					return err
				}
				continue
			}
			if err := s.svc.IngestJobResult(ctx, jobID, s.jobResult(c, d)); err != nil {
				return fmt.Errorf("ingest %s: %w", name, err)
			}
			// Decide everything before the current month; in the current month about a third.
			if d.inv.Date.Before(curMonth) || s.g.chance(0.3) {
				if err := s.decide(ctx, c, doc.ID, d, uploadAt); err != nil {
					return fmt.Errorf("decide %s: %w", name, err)
				}
			}
		}
	}
	return nil
}

func (s *seeder) jobResult(c *clientRec, d plannedDoc) service.JobResult {
	src, conf := "pdf_text", float32(0.93+float32(s.g.intn(6))/100)
	if d.xml {
		src, conf = "xml", 1
	}
	f := func(k, v string) service.JobField {
		return service.JobField{Field: k, Value: v, Confidence: conf, Source: src}
	}
	docType := "incoming_invoice"
	if d.outgoing {
		docType = "outgoing_invoice"
	}
	r := service.JobResult{DocType: docType, DocTypeConfidence: 0.96, Embedder: domain.EmbedderHashingV1, Provider: "local", Model: map[bool]string{true: "xrechnung-parser", false: "pdf-text+regeln"}[d.xml],
		Pages: []service.JobPage{{PageNo: 1, Text: invoiceText(d.inv)}},
		Fields: []service.JobField{f("supplier", d.inv.SupplierName), f("supplier_vat_id", d.inv.SupplierVat), f("invoice_no", d.inv.No),
			f("invoice_date", d.inv.Date.Format("2006-01-02")), f("net_cents", fmt.Sprint(d.inv.Net)), f("vat_cents", fmt.Sprint(d.inv.Vat)),
			f("gross_cents", fmt.Sprint(d.inv.Gross)), f("description", d.inv.Item), f("buyer", d.inv.BuyerName), f("currency", "EUR")},
		Chunks: []service.JobChunk{{Content: invoiceText(d.inv), Embedding: domain.HashEmbed(invoiceText(d.inv))}},
	}
	if !d.outgoing {
		acct := d.sup.Account
		key := d.sup.TaxKey
		mconf := float32(0.7 + float32(s.g.intn(26))/100)
		reason := fmt.Sprintf("Lieferant und Leistung „%s“ passen zu Konto %s.", d.sup.Item, acct)
		if s.g.chance(0.16) { // the model is sometimes wrong; the clerk corrects it
			acct, mconf = "4900", float32(0.38+float32(s.g.intn(20))/100)
			reason = "Unsichere Zuordnung: sonstige betriebliche Aufwendungen."
		}
		if c.Chart == "SKR04" {
			acct = skr04(acct)
		}
		r.Suggestion = &service.ModelSuggestion{Account: acct, TaxKey: key, Confidence: mconf, Reasoning: reason}
		r.Provider, r.Model = "demo-llm", "simuliert"
		r.Usage = []service.JobUsage{{Provider: "demo-llm", Model: "simuliert", Operation: "classify", InputTokens: int32(600 + s.g.intn(500)),
			OutputTokens: int32(60 + s.g.intn(80)), CostMicrocents: int64(9000 + s.g.intn(9000)), LatencyMS: int32(600 + s.g.intn(1400))}}
	}
	return r
}

// decide plays the clerk: confirm correct suggestions, correct wrong ones
// (which teaches a rule), occasionally reject.
func (s *seeder) decide(ctx context.Context, c *clientRec, docID uuid.UUID, d plannedDoc, uploadAt time.Time) error {
	det, err := s.svc.GetDocument(ctx, s.p(c.Advisor), docID)
	if err != nil {
		return err
	}
	var sgID uuid.UUID
	var sgAcct, sgKey string
	for _, sg := range det.Suggestions {
		if sg.Status == "open" {
			sgID, sgAcct, sgKey = sg.ID, sg.AccountNumber, sg.TaxKey
		}
	}
	if sgID == uuid.Nil {
		return nil
	}
	s.at(uploadAt.Add(time.Duration(4+s.g.intn(70)) * time.Hour))
	pr := s.p(c.Clerk)
	want, wantKey := "8400", "0"
	if !d.outgoing {
		want, wantKey = d.sup.Account, d.sup.TaxKey
	}
	if c.Chart == "SKR04" {
		want = skr04(want)
	}
	switch {
	case s.g.chance(0.01):
		return s.svc.RejectSuggestion(ctx, pr, sgID, service.DecisionInput{Comment: "Privat veranlasst, nicht buchen."})
	case sgAcct == want && sgKey == wantKey:
		_, err = s.svc.ConfirmSuggestion(ctx, pr, sgID, service.DecisionInput{})
	default:
		_, err = s.svc.CorrectSuggestion(ctx, pr, sgID, service.CorrectionInput{AccountNumber: want, TaxKey: wantKey, CreateRule: true,
			Comment: "Konto nach Leistungsart korrigiert."})
	}
	if err == nil {
		s.res.Bookings++
	}
	return err
}

func (s *seeder) exports(ctx context.Context) error {
	for i, c := range s.clients {
		if !c.Business {
			continue
		}
		upTo := 2
		if i%2 == 0 {
			upTo = 1
		}
		for back := 3; back >= upTo; back-- {
			from := monthStart(s.today, back)
			to := from.AddDate(0, 1, -1)
			s.at(to.AddDate(0, 0, 6+s.g.intn(4)).Add(9 * time.Hour))
			_, err := s.svc.CreateExport(ctx, s.p(c.Clerk), service.ExportInput{ClientID: c.ID, PeriodFrom: service.NewDate(from), PeriodTo: service.NewDate(to)})
			if err != nil {
				if strings.Contains(err.Error(), "keine freigegebenen") {
					continue
				}
				return err
			}
			s.res.Exports++
		}
	}
	return nil
}

func (s *seeder) assessments(ctx context.Context) error {
	n := 0
	for i, c := range s.clients {
		if i%3 != 0 && i != 0 {
			continue
		}
		var declared map[string]int64
		var raw []byte
		if err := s.svc.Store.Pool.QueryRow(ctx, `SELECT declared FROM tax_years WHERE client_id = $1 AND year = 2024`, c.ID).Scan(&raw); err != nil {
			return err
		}
		_ = json.Unmarshal(raw, &declared)
		taxType := "est"
		if _, ok := declared["festgesetzte_kst"]; ok {
			taxType = "kst"
		}
		fig := map[string]int64{}
		for _, f := range domain.AssessmentFields[taxType] {
			if v, ok := declared[f.Key]; ok {
				fig[f.Key] = v
			}
		}
		differs := n%5 == 1 || n%5 == 3 || i == 0
		if differs {
			// The tax office did not accept part of the deductions.
			switch taxType {
			case "est":
				fig["sonderausgaben"] = fig["sonderausgaben"] - s.g.between(800, 2600)*100
				fig["zu_versteuerndes_einkommen"] = fig["zu_versteuerndes_einkommen"] + s.g.between(800, 2600)*100
				fig["festgesetzte_est"] = fig["festgesetzte_est"] + s.g.between(300, 1200)*100
			case "kst":
				fig["einkommen"] = fig["einkommen"] + s.g.between(4000, 25000)*100
				fig["festgesetzte_kst"] = fig["einkommen"] * 15 / 100
			}
		} else if s.g.chance(0.4) {
			fig[domain.AssessmentFields[taxType][0].Key] += 37 // rounding cents only
		}
		issued := s.today.AddDate(0, 0, -(2 + s.g.intn(40)))
		s.at(issued.AddDate(0, 0, 5).Add(10 * time.Hour))
		pr := s.p(c.Clerk)
		det, err := s.svc.CreateAssessment(ctx, pr, service.AssessmentInput{ClientID: c.ID, TaxYear: 2024, TaxType: taxType, IssuedOn: service.NewDate(issued), Figures: fig})
		if err != nil {
			return fmt.Errorf("assessment %s: %w", c.Name, err)
		}
		n++
		if !differs {
			if issued.Before(s.today.AddDate(0, 0, -10)) {
				if _, err := s.svc.SetAssessmentStatus(ctx, pr, det.Assessment.ID, "ok"); err != nil {
					return err
				}
			}
			continue
		}
		if n%2 == 0 || i == 0 {
			if _, err := s.svc.DraftObjection(ctx, pr, det.Assessment.ID); err != nil {
				return fmt.Errorf("objection %s: %w", c.Name, err)
			}
		}
	}
	return nil
}

func (s *seeder) requestsMessagesTasks(ctx context.Context) error {
	secretaries := s.byRole(access.Sekretariat)
	due := service.NewDate(s.today.AddDate(0, 0, 14))
	for i, c := range s.clients {
		pr := s.p(c.Clerk)
		s.at(s.now.Add(-time.Duration(2+s.g.intn(200)) * time.Hour))
		if i%4 == 0 {
			items := []service.DocumentRequestItemInput{{Label: "Kontoauszüge", DocType: "bank_statement", PeriodLabel: monthStart(s.today, 1).Format("01/2006")}}
			if c.Business {
				items = append(items, service.DocumentRequestItemInput{Label: "Kassenbuch", DocType: "other", PeriodLabel: monthStart(s.today, 1).Format("01/2006")})
			} else {
				items = append(items, service.DocumentRequestItemInput{Label: "Lohnsteuerbescheinigung 2025", DocType: "payroll", PeriodLabel: "2025"},
					service.DocumentRequestItemInput{Label: "Spendenbescheinigungen 2025", DocType: "other", PeriodLabel: "2025"})
			}
			title := "Unterlagen für die Buchhaltung " + monthStart(s.today, 1).Format("01/2006")
			if !c.Business {
				title = "Unterlagen für die Einkommensteuererklärung 2025"
			}
			if _, err := s.svc.CreateDocumentRequest(ctx, pr, service.DocumentRequestInput{ClientID: c.ID, Title: title,
				Message: "Bitte laden Sie die folgenden Unterlagen im Portal hoch. Vielen Dank!", DueOn: &due, Items: items}); err != nil {
				return fmt.Errorf("request: %w", err)
			}
		}
		if i%3 == 0 {
			if _, err := s.svc.SendMessage(ctx, s.portal(c), service.MessageInput{Subject: pick(s.g, []string{"Frage zur Vorauszahlung", "Neue Bankverbindung", "Rechnung nachgereicht", "Termin im Januar?"}),
				Body: "Guten Tag,\n\nkönnten Sie mir dazu kurz Rückmeldung geben? Die Unterlagen habe ich im Portal hochgeladen.\n\nViele Grüße\n" + c.Name}); err != nil {
				return fmt.Errorf("message: %w", err)
			}
			if s.g.chance(0.6) {
				if _, err := s.svc.SendMessage(ctx, pr, service.MessageInput{ClientID: c.ID, Subject: "Re: Ihre Nachricht",
					Body: "Guten Tag,\n\nvielen Dank, wir haben alles erhalten und melden uns, sobald die Buchhaltung abgeschlossen ist.\n\nFreundliche Grüße\n" + c.Clerk.Name}); err != nil {
					return err
				}
			}
		}
		if i%7 == 2 {
			a, err := s.svc.RequestApproval(ctx, pr, service.ApprovalInput{ClientID: c.ID, Title: "Freigabe Umsatzsteuer-Voranmeldung " + monthStart(s.today, 1).Format("01/2006"),
				Description: "Bitte prüfen Sie die Voranmeldung und geben Sie sie zur Übermittlung frei."})
			if err != nil {
				return fmt.Errorf("approval: %w", err)
			}
			if s.g.chance(0.5) {
				if _, err := s.svc.DecideApproval(ctx, s.portal(c), a.ID, service.ApprovalDecision{Approve: true, Comment: "Passt, danke."}); err != nil {
					return err
				}
			}
		}
		if i%3 == 1 {
			d := service.NewDate(s.today.AddDate(0, 0, -5+s.g.intn(25)))
			cid := c.ID
			t, err := s.svc.CreateTask(ctx, pr, service.TaskInput{ClientID: &cid, Title: pick(s.g, []string{"Kontenabstimmung Bank", "Anlagenverzeichnis aktualisieren",
				"Umsatzsteuer-Sonderprüfung vorbereiten", "Lohnunterlagen prüfen", "Rückfrage Bewirtungsbelege klären"}),
				Description: "Bitte bis zum Fälligkeitsdatum erledigen.", Audience: "internal", Priority: pick(s.g, []string{"low", "normal", "normal", "high"}), DueOn: &d, AssigneeID: &c.Clerk.ID})
			if err != nil {
				return fmt.Errorf("task: %w", err)
			}
			if d.Before(s.today) && s.g.chance(0.6) {
				if _, err := s.svc.UpdateTask(ctx, pr, t.ID, service.TaskUpdate{Title: t.Title, Description: t.Description, Status: "done", Priority: t.Priority, DueOn: &d, AssigneeID: t.AssigneeID}); err != nil {
					return err
				}
			}
		}
	}
	// Front-office tasks without client.
	for _, title := range []string{"Post vom Finanzamt scannen", "Fortbildungsnachweise sammeln", "Urlaubsplanung Januar"} {
		d := service.NewDate(s.today.AddDate(0, 0, 3+s.g.intn(10)))
		as := secretaries[0].ID
		if _, err := s.svc.CreateTask(ctx, s.p(secretaries[0]), service.TaskInput{Title: title, Audience: "internal", Priority: "normal", DueOn: &d, AssigneeID: &as}); err != nil {
			return err
		}
	}
	// Two privacy requests from the portal.
	for _, c := range s.clients[5:7] {
		if _, err := s.svc.CreateDSGVORequest(ctx, s.portal(c), service.DSGVORequestInput{Kind: "export", Note: "Bitte senden Sie mir eine Kopie meiner Daten."}); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) timeAndFees(ctx context.Context) error {
	acts := []string{"Laufende Finanzbuchhaltung", "Umsatzsteuer-Voranmeldung erstellt", "Belegprüfung und Kontierung", "Telefonat mit Mandant",
		"Bescheidprüfung", "Lohnabrechnung", "Vorbereitung Jahresabschluss", "Rückfragen Finanzamt"}
	for _, c := range s.clients {
		for back := 3; back >= 0; back-- {
			ms := monthStart(s.today, back)
			for k := 0; k < 2+s.g.intn(4); k++ {
				d := ms.AddDate(0, 0, s.g.intn(27))
				if d.After(s.today) {
					continue
				}
				user := c.Clerk.ID
				if s.g.chance(0.25) {
					user = c.Advisor.ID
				}
				if err := s.exec(ctx, `INSERT INTO time_entries (firm_id, client_id, user_id, work_date, minutes, activity, billable) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
					s.firm, c.ID, user, d, 15*(1+s.g.intn(12)), pick(s.g, acts), s.g.chance(0.9)); err != nil {
					return err
				}
			}
		}
	}
	// Bill the two previous quarters' months for every other client.
	for i, c := range s.clients {
		if i%2 != 0 {
			continue
		}
		for back := 3; back >= 2; back-- {
			from := monthStart(s.today, back)
			to := from.AddDate(0, 1, -1)
			s.at(to.AddDate(0, 0, 3).Add(11 * time.Hour))
			inv, err := s.svc.CreateFeeInvoice(ctx, s.p(c.Advisor), service.FeeInvoiceInput{ClientID: c.ID, PeriodFrom: service.NewDate(from), PeriodTo: service.NewDate(to)})
			if err != nil {
				if strings.Contains(err.Error(), "keine abrechenbaren") {
					continue
				}
				return fmt.Errorf("fee invoice: %w", err)
			}
			if back == 3 || s.g.chance(0.6) {
				if _, err := s.svc.MarkFeeInvoicePaid(ctx, s.p(c.Advisor), inv.Invoice.ID); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *seeder) knowledge(ctx context.Context) error {
	s.at(s.now.AddDate(0, -2, 0))
	for _, n := range firmNotes {
		if _, err := s.svc.AddKnowledgeNote(ctx, s.p(s.owner), service.KnowledgeNoteInput{Title: n.Title, Content: n.Body}); err != nil {
			return err
		}
	}
	// A short sample conversation for the demo advisor, answered by the real retrieval.
	s.at(s.now.Add(-26 * time.Hour))
	demo := s.p(s.demo[access.Berater])
	cs, err := s.svc.CreateChatSession(ctx, demo, service.ChatSessionInput{Title: "Bewirtung und GWG"})
	if err != nil {
		return err
	}
	for _, q := range []string{"Wie viel Prozent der Bewirtungskosten sind abziehbar?", "Bis zu welchem Betrag ist ein GWG sofort abschreibbar?"} {
		if _, err := s.svc.Ask(ctx, demo, cs.ID, service.AskInput{Question: q}); err != nil {
			return err
		}
	}
	cid := s.clients[0].ID
	cs2, err := s.svc.CreateChatSession(ctx, demo, service.ChatSessionInput{ClientID: &cid, Title: "Bäckerei Hoffmann: Energiekosten"})
	if err != nil {
		return err
	}
	_, err = s.svc.Ask(ctx, demo, cs2.ID, service.AskInput{Question: "Welche Rechnungen der Stadtwerke liegen vor?"})
	return err
}

// finish moves database timestamps from "seed time" to the simulated moments
// and restores normal limits. Immutability triggers are suspended only here.
func (s *seeder) finish(ctx context.Context) error {
	stmts := []string{
		`UPDATE documents d SET created_at = sub.at, updated_at = sub.at
		 FROM (SELECT f.document_id, LEAST(
		           f.value::date + (1 + abs(hashtext(f.document_id::text)) % 4) * interval '1 day' + interval '9 hours',
		           -- recent invoices: somewhere between invoice date and now, not all at "now"
		           f.value::date + (now() - interval '30 minutes' - f.value::date) * ((abs(hashtext(f.document_id::text)) % 997) / 997.0)) AS at
		       FROM extracted_fields f WHERE f.field = 'invoice_date') sub
		 WHERE sub.document_id = d.id AND d.firm_id = $1`,
		`UPDATE documents SET created_at = LEAST(created_at, now() - interval '30 minutes'), updated_at = LEAST(updated_at, now() - interval '30 minutes') WHERE firm_id = $1`,
		`UPDATE upload_batches b SET created_at = d.created_at FROM documents d WHERE d.batch_id = b.id AND d.firm_id = $1`,
		`UPDATE extraction_jobs j SET queued_at = d.created_at, started_at = d.created_at + interval '20 seconds',
		    finished_at = CASE WHEN j.finished_at IS NOT NULL THEN d.created_at + interval '45 seconds' END
		 FROM documents d WHERE d.id = j.document_id AND d.firm_id = $1`,
		`UPDATE booking_suggestions s SET created_at = d.created_at + interval '1 minute' FROM documents d WHERE d.id = s.document_id AND d.firm_id = $1`,
		`UPDATE booking_entries b SET created_at = LEAST(d.created_at + (1 + abs(hashtext(b.id::text)) % 3) * interval '1 day', now() - interval '10 minutes'),
		    approved_at = LEAST(d.created_at + (1 + abs(hashtext(b.id::text)) % 3) * interval '1 day', now() - interval '10 minutes')
		 FROM documents d WHERE d.id = b.document_id AND b.firm_id = $1`,
		`UPDATE review_decisions r SET created_at = b.created_at FROM booking_entries b WHERE b.suggestion_id = r.suggestion_id AND b.firm_id = $1`,
		`UPDATE ai_audit_log a SET created_at = d.created_at + interval '1 minute' FROM documents d WHERE a.subject_type = 'document' AND a.subject_id = d.id AND a.firm_id = $1`,
		`UPDATE ai_audit_log a SET created_at = s.created_at, decided_at = CASE WHEN a.decided_at IS NOT NULL THEN b.created_at END
		 FROM booking_suggestions s LEFT JOIN booking_entries b ON b.suggestion_id = s.id
		 WHERE a.subject_type = 'booking_suggestion' AND a.subject_id = s.id AND a.firm_id = $1`,
		`UPDATE llm_usage SET created_at = now() - (abs(hashtext(id::text)) % (100*24)) * interval '1 hour' WHERE firm_id = $1`,
		`UPDATE notifications n SET read_at = n.created_at + interval '2 hours' FROM users u WHERE u.id = n.user_id AND u.firm_id = $1 AND random() < 0.7`,
		`UPDATE firm_settings SET daily_upload_limit = 200 WHERE firm_id = $1`,
	}
	for _, q := range stmts {
		if err := s.exec(ctx, q, s.firm); err != nil {
			return fmt.Errorf("%.60s…: %w", q, err)
		}
	}
	// Exports and the audit trail are immutable; only the seed may rewrite their timestamps.
	tx, err := s.svc.Store.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, q := range []string{
		`ALTER TABLE datev_exports DISABLE TRIGGER datev_exports_immutable`,
		`ALTER TABLE audit_events DISABLE TRIGGER audit_events_immutable`,
		`UPDATE datev_exports SET created_at = period_to + (6 + abs(hashtext(id::text)) % 4) * interval '1 day' + interval '9 hours' WHERE firm_id = '` + s.firm.String() + `'`,
		`UPDATE audit_events e SET created_at = b.created_at FROM booking_entries b WHERE e.entity_type = 'booking_entry' AND e.entity_id = b.id::text`,
		`UPDATE audit_events e SET created_at = x.created_at FROM datev_exports x WHERE e.entity_type = 'datev_export' AND e.entity_id = x.id::text`,
		`ALTER TABLE audit_events ENABLE TRIGGER audit_events_immutable`,
		`ALTER TABLE datev_exports ENABLE TRIGGER datev_exports_immutable`,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("%.60s…: %w", q, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.svc.Now = time.Now
	return nil
}
