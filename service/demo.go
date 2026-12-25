package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"app/domain"
	"app/store"
)

// ErrDemoExists means the database already holds household data.
var ErrDemoExists = errors.New("demo data requires an empty database")

type demo struct {
	svc      *Service
	ctx      context.Context
	tx       store.Querier
	today    string
	month    string
	err      error
	members  map[string]string
	accounts map[string]string
	cards    map[string]string
	cats     map[string]string
}

// SeedDemo fills an empty database with a household's worth of data so the
// screens, charts, filters and forecast can be explored right away.
func (s *Service) SeedDemo(ctx context.Context) error {
	return s.tx(ctx, func(ctx context.Context, tx store.Querier) error {
		for _, table := range []string{"members", "accounts", "cards", "rules", "entries", "assets"} {
			rows, err := store.Select(ctx, tx, table, "deleted_at IS NULL LIMIT 1")
			if err != nil {
				return err
			}
			if len(rows) > 0 {
				return ErrDemoExists
			}
		}
		d := &demo{
			svc: s, ctx: ctx, tx: tx,
			today: s.Today(ctx), month: s.ThisMonth(ctx),
			members: map[string]string{}, accounts: map[string]string{},
			cards: map[string]string{}, cats: map[string]string{},
		}
		return d.seed()
	})
}

func (d *demo) add(resource string, in Input) string {
	if d.err != nil {
		return ""
	}
	res, _ := Lookup(resource)
	var id int64
	d.err = d.svc.saveIn(d.ctx, d.tx, res, 0, in, Options{}, &id)
	return strconv.FormatInt(id, 10)
}

func (d *demo) cat(kind, name string) string {
	return d.cats[kind+":"+name]
}

func (d *demo) seed() error {
	categories, err := store.Select(d.ctx, d.tx, "categories", "deleted_at IS NULL")
	if err != nil {
		return err
	}
	for _, c := range categories {
		d.cats[c.Str("kind")+":"+c.Str("name_en")] = strconv.FormatInt(c.Int("id"), 10)
	}

	d.members["דנה"] = d.add("members", Input{"name": "דנה"})
	d.members["יואב"] = d.add("members", Input{"name": "יואב"})

	d.accounts["bank"] = d.add("accounts", Input{"name": "בנק משותף", "kind": "bank", "currency": "ILS", "opening": "15000"})
	d.accounts["cash"] = d.add("accounts", Input{"name": "מזומן", "kind": "cash", "currency": "ILS", "opening": "800"})
	d.accounts["savings"] = d.add("accounts", Input{"name": "חיסכון דולרי", "kind": "savings", "currency": "USD", "opening": "4000"})
	if d.err != nil {
		return d.err
	}

	d.cards["ויזה"] = d.add("cards", Input{"name": "ויזה", "member_id": d.members["דנה"], "bill_day": "5", "account_id": d.accounts["bank"]})
	d.cards["אמריקן אקספרס"] = d.add("cards", Input{"name": "אמריקן אקספרס", "member_id": d.members["יואב"], "bill_day": "18", "account_id": d.accounts["bank"]})
	if d.err != nil {
		return d.err
	}

	d.rules()
	if d.err != nil {
		return d.err
	}
	d.entries()
	if d.err != nil {
		return d.err
	}
	d.bills()
	if d.err != nil {
		return d.err
	}
	d.worth()
	return d.err
}

func (d *demo) rules() {
	start := domain.DayOfMonth(domain.AddMonths(d.month, -6), 1)
	monthly := []Input{
		{"kind": "income", "name": "משכורת דנה", "amount": "18500", "currency": "ILS", "freq": "monthly", "every": "1", "start_date": start, "member_id": d.members["דנה"], "category_id": d.cat("income", "Salary"), "account_id": d.accounts["bank"]},
		{"kind": "income", "name": "משכורת יואב", "amount": "14200", "currency": "ILS", "freq": "monthly", "every": "1", "start_date": start, "member_id": d.members["יואב"], "category_id": d.cat("income", "Salary"), "account_id": d.accounts["bank"]},
		{"kind": "income", "name": "קצבת ילדים", "amount": "580", "currency": "ILS", "freq": "monthly", "every": "1", "start_date": start, "member_id": d.members["דנה"], "category_id": d.cat("income", "Benefits"), "account_id": d.accounts["bank"]},
		{"kind": "expense", "name": "שכר דירה", "amount": "6800", "currency": "ILS", "freq": "monthly", "every": "1", "start_date": start, "member_id": d.members["דנה"], "category_id": d.cat("expense", "Housing"), "account_id": d.accounts["bank"]},
		{"kind": "expense", "name": "חשבון חשמל", "amount": "410", "currency": "ILS", "freq": "monthly", "every": "1", "start_date": start, "member_id": d.members["יואב"], "category_id": d.cat("expense", "Bills"), "account_id": d.accounts["bank"]},
		{"kind": "expense", "name": "ספוטיפיי", "amount": "29.90", "currency": "ILS", "freq": "monthly", "every": "1", "start_date": start, "member_id": d.members["יואב"], "category_id": d.cat("expense", "Leisure"), "account_id": d.accounts["bank"]},
		{"kind": "transfer", "name": "העברה למזומן", "amount": "500", "currency": "ILS", "freq": "monthly", "every": "1", "start_date": start, "member_id": d.members["דנה"], "account_id": d.accounts["bank"], "to_account_id": d.accounts["cash"]},
	}
	for _, in := range monthly {
		d.add("recurring", in)
	}
}

func (d *demo) entries() {
	for i := 6; i >= 0; i-- {
		m := domain.AddMonths(d.month, -i)
		day := func(n int) string { return domain.DayOfMonth(m, n) }
		who, other := "דנה", "יואב"
		if i%2 == 1 {
			who, other = other, who
		}
		spend := func(name, amount, category, member, account, currency, date string) {
			d.add("entries", Input{
				"kind": "expense", "name": name, "amount": amount, "currency": currency,
				"date": date, "member_id": d.members[member], "category_id": d.cat("expense", category),
				"account_id": d.accounts[account],
			})
		}
		if day(22) <= d.today {
			spend("סופרמרקט", fmt.Sprintf("%d.50", 620+i*37), "Food", who, "bank", "ILS", day(22))
		}
		if day(14) <= d.today {
			spend("דלק", fmt.Sprintf("%d", 180+i*13), "Transport", other, "cash", "ILS", day(14))
		}
		if day(19) <= d.today {
			spend("מסעדה", fmt.Sprintf("%d", 140+i*29), "Leisure", who, "bank", "ILS", day(19))
		}
		if i == 5 || i == 2 {
			spend("רופא", "260", "Health", other, "bank", "ILS", day(11))
		}
		if i == 4 || i == 1 || i == 0 {
			spend("קניות באמזון", "49.90", "Other", who, "bank", "USD", day(16))
		}
		if i == 3 && day(25) <= d.today {
			d.add("entries", Input{
				"kind": "income", "name": "החזר מס", "amount": "2400", "currency": "ILS",
				"date": day(25), "member_id": d.members["דנה"], "category_id": d.cat("income", "Other income"),
				"account_id": d.accounts["bank"],
			})
		}
		if i == 2 && day(24) <= d.today {
			d.add("entries", Input{
				"kind": "transfer", "name": "העברה לחיסכון", "amount": "1000", "currency": "ILS",
				"date": day(24), "member_id": d.members["יואב"],
				"account_id": d.accounts["bank"], "to_account_id": d.accounts["cash"],
			})
		}
	}

	future := time.Now().AddDate(0, 0, 5).Format(domain.DateLayout)
	d.add("entries", Input{
		"kind": "expense", "name": "טיסה", "amount": "1200", "currency": "EUR",
		"date": future, "member_id": d.members["דנה"], "category_id": d.cat("expense", "Leisure"),
		"account_id": d.accounts["bank"], "confirmed": "0",
	})
}

func (d *demo) bills() {
	for i := 2; i >= -1; i-- {
		m := domain.AddMonths(d.month, -i)
		for _, card := range []struct{ name, amount string }{{"ויזה", fmt.Sprintf("%d", 1200+i*120)}, {"אמריקן אקספרס", fmt.Sprintf("%d", 850+i*90)}} {
			day := 5
			if card.name == "אמריקן אקספרס" {
				day = 18
			}
			d.add("card-bills", Input{
				"card_id": d.cards[card.name], "amount": card.amount,
				"date": domain.DayOfMonth(m, day),
			})
		}
	}
}

// worth adds assets with a year and a half of history and a few investments.
func (d *demo) worth() {
	const months = 18
	for _, a := range []struct {
		name, category, member, liquid, included string
		start, step                              int64 // whole shekels
	}{
		{"עו\"ש", "cash", "", "1", "1", 42000, 900},
		{"תיק השקעות", "stocks", "", "1", "1", 280000, 9500},
		{"פנסיה דנה", "stocks", "דנה", "0", "1", 190000, 5200},
		{"קרן השתלמות יואב", "stocks", "יואב", "0", "1", 95000, 3100},
		{"דירה", "realestate", "", "0", "1", 1650000, 4000},
		{"משכנתא", "mortgage", "", "0", "1", 980000, -4200},
		{"כרטיסי אשראי", "loan", "", "1", "1", 11000, 120},
		{"חיסכון לילדים", "stocks", "", "0", "0", 21000, 1100},
	} {
		id := d.add("assets", Input{"name": a.name, "category": a.category, "currency": "ILS",
			"member_id": d.members[a.member], "liquid": a.liquid, "included": a.included})
		for i := months; i >= 0 && d.err == nil; i-- {
			// A wobble keeps the chart from being a straight line.
			value := a.start + a.step*int64(months-i) + a.step*int64(i%4-1)
			asset, _ := strconv.ParseInt(id, 10, 64)
			d.err = saveValue(d.ctx, d.tx, asset, domain.AddMonths(d.month, -i), value*100, domain.RateScale)
		}
	}
	broker := d.add("assets", Input{"name": "ברוקר", "category": "stocks", "currency": "USD"})
	rate := LiveRates(d.ctx).Rate("USD", domain.RateScale)
	brokerID, _ := strconv.ParseInt(broker, 10, 64)
	// Past months only; this month is priced from the holdings.
	for i := months; i > 0 && d.err == nil; i-- {
		d.err = saveValue(d.ctx, d.tx, brokerID, domain.AddMonths(d.month, -i), (27_000+450*int64(months-i))*100, rate)
	}
	for _, h := range []struct{ name, symbol, quantity, cost string }{
		{"iShares Core S&P 500", "CSPX.L", "25", "480"},
		{"iShares MSCI ACWI", "ISAC.L", "120", "82"},
		{"Ethereum", "ETH-USD", "0.75", "1900"},
	} {
		d.add("holdings", Input{"asset_id": broker, "name": h.name, "symbol": h.symbol, "currency": "USD", "quantity": h.quantity, "cost": h.cost})
	}
}
