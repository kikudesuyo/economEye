// Firestore (economeye-d5146) と Firebase Auth から Neon へ移すための一時スクリプト。
// 既定はドライラン (トランザクションを巻き戻す)。--apply で書き込む。
// DATABASE_URL が無いときは、元データの集計だけ表示する。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	project = "economeye-d5146"
	docRoot = "projects/" + project + "/databases/(default)/documents/"
)

var janRe = regexp.MustCompile(`^[0-9]{13}$`)

type fsDoc struct {
	Name       string                     `json:"name"`
	Fields     map[string]json.RawMessage `json:"fields"`
	CreateTime time.Time                  `json:"createTime"`
}

type client struct {
	token string
	hc    *http.Client
}

func (c *client) get(u string, out any) error {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("x-goog-user-project", project)
	res, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("GET %s: %s", strings.SplitN(u, "?", 2)[0], res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func (c *client) collection(name string) ([]fsDoc, error) {
	var all []fsDoc
	tok := ""
	for {
		u := "https://firestore.googleapis.com/v1/" + strings.TrimSuffix(docRoot, "/") + "/" + name + "?pageSize=300"
		if tok != "" {
			u += "&pageToken=" + url.QueryEscape(tok)
		}
		var r struct {
			Documents     []fsDoc `json:"documents"`
			NextPageToken string  `json:"nextPageToken"`
		}
		if err := c.get(u, &r); err != nil {
			return nil, err
		}
		all = append(all, r.Documents...)
		if r.NextPageToken == "" {
			return all, nil
		}
		tok = r.NextPageToken
	}
}

type authUser struct {
	LocalID   string `json:"localId"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
}

func (c *client) authUsers() ([]authUser, error) {
	var all []authUser
	tok := ""
	for {
		u := "https://identitytoolkit.googleapis.com/v1/projects/" + project + "/accounts:batchGet?maxResults=1000"
		if tok != "" {
			u += "&nextPageToken=" + url.QueryEscape(tok)
		}
		var r struct {
			Users         []authUser `json:"users"`
			NextPageToken string     `json:"nextPageToken"`
		}
		if err := c.get(u, &r); err != nil {
			return nil, err
		}
		all = append(all, r.Users...)
		if r.NextPageToken == "" {
			return all, nil
		}
		tok = r.NextPageToken
	}
}

// Firestore の値の取り出し
func str(d fsDoc, k string) (string, bool) {
	var v struct {
		S *string `json:"stringValue"`
	}
	if raw, ok := d.Fields[k]; ok && json.Unmarshal(raw, &v) == nil && v.S != nil {
		return *v.S, true
	}
	return "", false
}

func refs(d fsDoc, k string) []string {
	var v struct {
		A struct {
			Values []struct {
				R string `json:"referenceValue"`
			} `json:"values"`
		} `json:"arrayValue"`
	}
	var out []string
	if raw, ok := d.Fields[k]; ok && json.Unmarshal(raw, &v) == nil {
		for _, x := range v.A.Values {
			out = append(out, strings.TrimPrefix(x.R, docRoot))
		}
	}
	return out
}

type price struct {
	date  time.Time
	value *int32
}

func prices(d fsDoc, rep *report, item string) []price {
	var v struct {
		A struct {
			Values []struct {
				M struct {
					F struct {
						Date  struct{ S *string `json:"stringValue"` } `json:"date"`
						Value struct {
							I *string `json:"integerValue"`
							N *string `json:"nullValue"`
						} `json:"value"`
					} `json:"fields"`
				} `json:"mapValue"`
			} `json:"values"`
		} `json:"arrayValue"`
	}
	var out []price
	raw, ok := d.Fields["prices"]
	if !ok || json.Unmarshal(raw, &v) != nil {
		return nil
	}
	for _, x := range v.A.Values {
		rep.n["prices (元)"]++
		if x.M.F.Date.S == nil {
			rep.skip("price: 日付なし (" + item + ")")
			continue
		}
		t, err := time.Parse("2006/01/02", *x.M.F.Date.S)
		if err != nil {
			rep.skip("price: 日付が不正 (" + item + ")")
			continue
		}
		p := price{date: t}
		if x.M.F.Value.I != nil {
			n, err := strconv.ParseInt(*x.M.F.Value.I, 10, 32)
			if err != nil || n < 0 {
				rep.skip("price: 値が不正 (" + item + ")")
				continue
			}
			n32 := int32(n)
			p.value = &n32
		} else {
			rep.n["price value null→NULL"]++
		}
		out = append(out, p)
	}
	return out
}

type report struct {
	n     map[string]int
	notes []string
}

func (r *report) skip(s string) { r.notes = append(r.notes, s); r.n["スキップ"]++ }

type user struct {
	uid, email string
	created    time.Time
}
type item struct {
	fsID, owner, jan, name, cond, image, url string
	created                                  time.Time
	prices                                   []price
}
type tag struct {
	fsID, owner, name string
	items             []string // Firestore item id
	created           time.Time
}

func lastSeg(s string) string { return s[strings.LastIndex(s, "/")+1:] }

func main() {
	apply := flag.Bool("apply", false, "書き込む (既定はドライラン: 巻き戻す)")
	account := flag.String("account", "h.kiku1224@gmail.com", "gcloud のアカウント")
	flag.Parse()
	if err := run(*apply, *account); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

func run(apply bool, account string) error {
	out, err := exec.Command("gcloud", "auth", "print-access-token", "--account="+account).Output()
	if err != nil {
		return fmt.Errorf("gcloud のトークン取得に失敗")
	}
	c := &client{token: strings.TrimSpace(string(out)), hc: &http.Client{Timeout: 60 * time.Second}}
	rep := &report{n: map[string]int{}}

	au, err := c.authUsers()
	if err != nil {
		return err
	}
	fu, err := c.collection("users")
	if err != nil {
		return err
	}
	fi, err := c.collection("items")
	if err != nil {
		return err
	}
	ft, err := c.collection("tags")
	if err != nil {
		return err
	}
	rep.n["Auth ユーザー (全体)"] = len(au)
	rep.n["Firestore users"] = len(fu)
	rep.n["Firestore items"] = len(fi)
	rep.n["Firestore tags"] = len(ft)

	// users: Firestore の users/{uid} と Auth の localId を突き合わせ、メールは Auth から
	authBy := map[string]authUser{}
	for _, a := range au {
		authBy[a.LocalID] = a
	}
	var users []user
	seenEmail := map[string]string{}
	itemOwner := map[string]string{}
	tagOwner := map[string]string{}
	for _, d := range fu {
		uid := lastSeg(d.Name)
		a, ok := authBy[uid]
		email := strings.ToLower(strings.TrimSpace(a.Email))
		if !ok || email == "" {
			rep.skip("user: Auth にメールが無い (" + uid[:6] + "…)")
			continue
		}
		if prev, dup := seenEmail[email]; dup {
			rep.skip("user: メール重複 (" + uid[:6] + "… と " + prev[:6] + "…)")
			continue
		}
		seenEmail[email] = uid
		created := d.CreateTime
		if ms, err := strconv.ParseInt(a.CreatedAt, 10, 64); err == nil && ms > 0 {
			created = time.UnixMilli(ms)
		}
		users = append(users, user{uid: uid, email: email, created: created})
		for _, r := range refs(d, "itemRefs") {
			itemOwner[lastSeg(r)] = uid
		}
		for _, r := range refs(d, "tagRefs") {
			tagOwner[lastSeg(r)] = uid
		}
	}
	rep.n["Auth のみ (Firestore に users 無し)"] = countNoFS(au, fu)

	// items
	var items []item
	seenKey := map[string]string{}
	itemByFS := map[string]*item{}
	for _, d := range fi {
		id := lastSeg(d.Name)
		it := item{fsID: id, owner: itemOwner[id], created: d.CreateTime}
		it.jan, _ = str(d, "janCode")
		it.name, _ = str(d, "itemName")
		it.image, _ = str(d, "imageId")
		it.url, _ = str(d, "url")
		cond, ok := str(d, "condition")
		if !ok || cond == "" {
			cond = "both"
			rep.n["condition 無し→both"]++
		}
		it.cond = cond
		short := id
		if len(short) > 6 {
			short = short[:6] + "…"
		}
		switch {
		case it.owner == "":
			rep.skip("item: 所有者不明 (" + short + ")")
			continue
		case !janRe.MatchString(it.jan):
			rep.skip("item: jan_code が不正 (" + short + ")")
			continue
		case it.name == "":
			rep.skip("item: 商品名が空 (" + short + ")")
			continue
		case cond != "new" && cond != "used" && cond != "both":
			rep.skip("item: condition が不正 (" + short + ")")
			continue
		}
		key := it.owner + "|" + it.jan + "|" + it.cond
		if prev, dup := seenKey[key]; dup {
			rep.skip("item: (user, jan, condition) 重複 (" + short + " は " + prev + " と同じ)")
			continue
		}
		seenKey[key] = short
		it.prices = prices(d, rep, short)
		items = append(items, it)
	}
	for i := range items {
		itemByFS[items[i].fsID] = &items[i]
	}

	// tags: tagRefs で所有者を決め、無ければ itemRefs から辿る
	var tags []tag
	seenTag := map[string]bool{}
	for _, d := range ft {
		id := lastSeg(d.Name)
		t := tag{fsID: id, owner: tagOwner[id], created: d.CreateTime}
		t.name, _ = str(d, "tagName")
		for _, r := range refs(d, "itemRefs") {
			t.items = append(t.items, lastSeg(r))
		}
		if t.owner == "" {
			owners := map[string]bool{}
			for _, i := range t.items {
				if o := itemOwner[i]; o != "" {
					owners[o] = true
				}
			}
			if len(owners) == 1 {
				for o := range owners {
					t.owner = o
				}
				rep.n["tag: itemRefs から所有者を決定"]++
			}
		}
		short := id[:6] + "…"
		if t.owner == "" {
			rep.skip(fmt.Sprintf("tag: 所有者不明 (%s, 名前 %q, itemRefs %d 件)", short, t.name, len(t.items)))
			continue
		}
		if t.name == "" || seenTag[t.owner+"|"+t.name] {
			rep.skip("tag: 名前が空か重複 (" + short + ")")
			continue
		}
		seenTag[t.owner+"|"+t.name] = true
		tags = append(tags, t)
	}

	rep.n["移行対象 users"] = len(users)
	rep.n["移行対象 items"] = len(items)
	np := 0
	for _, it := range items {
		np += len(it.prices)
	}
	rep.n["移行対象 item_prices"] = np
	rep.n["移行対象 tags"] = len(tags)

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL != "" {
		ins, err := write(dbURL, apply, users, items, tags, itemByFS)
		if err != nil {
			return err
		}
		for k, v := range ins {
			rep.n[k] = v
		}
	} else {
		fmt.Println("DATABASE_URL 未設定: 元データの集計のみ")
	}

	mode := "ドライラン (巻き戻し)"
	if apply {
		mode = "適用 (コミット)"
	}
	if dbURL == "" {
		mode = "DB なし"
	}
	fmt.Println("モード:", mode)
	keys := make([]string, 0, len(rep.n))
	for k := range rep.n {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  %-40s %d\n", k, rep.n[k])
	}
	if len(rep.notes) > 0 {
		fmt.Println("スキップ・要確認の内訳:")
		for _, s := range rep.notes {
			fmt.Println("  -", s)
		}
	}
	return nil
}

func countNoFS(au []authUser, fu []fsDoc) int {
	in := map[string]bool{}
	for _, d := range fu {
		in[lastSeg(d.Name)] = true
	}
	n := 0
	for _, a := range au {
		if !in[a.LocalID] {
			n++
		}
	}
	return n
}

func write(dbURL string, apply bool, users []user, items []item, tags []tag, byFS map[string]*item) (map[string]int, error) {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("DB に接続できません")
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	res := map[string]int{}

	uid := map[string]string{} // firestore uid -> pg id
	for _, u := range users {
		var id string
		err := tx.QueryRow(ctx, `INSERT INTO users (email, password_hash, created_at) VALUES ($1, '!', $2)
			ON CONFLICT (email) DO NOTHING RETURNING id`, u.email, u.created).Scan(&id)
		if err == pgx.ErrNoRows {
			res["DB users 既存"]++
			err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, u.email).Scan(&id)
		} else if err == nil {
			res["DB users 追加"]++
		}
		if err != nil {
			return nil, fmt.Errorf("users: %w", err)
		}
		uid[u.uid] = id
	}

	iid := map[string]string{} // firestore item id -> pg id
	for _, it := range items {
		var id string
		err := tx.QueryRow(ctx, `INSERT INTO items (user_id, jan_code, item_name, condition, image_url, url, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (user_id, jan_code, condition) DO NOTHING RETURNING id`,
			uid[it.owner], it.jan, it.name, it.cond, it.image, it.url, it.created).Scan(&id)
		if err == pgx.ErrNoRows {
			res["DB items 既存"]++
			err = tx.QueryRow(ctx, `SELECT id FROM items WHERE user_id=$1 AND jan_code=$2 AND condition=$3`,
				uid[it.owner], it.jan, it.cond).Scan(&id)
		} else if err == nil {
			res["DB items 追加"]++
		}
		if err != nil {
			return nil, fmt.Errorf("items: %w", err)
		}
		iid[it.fsID] = id
		if len(it.prices) == 0 {
			continue
		}
		dates := make([]time.Time, len(it.prices))
		vals := make([]*int32, len(it.prices))
		for i, p := range it.prices {
			dates[i], vals[i] = p.date, p.value
		}
		tag, err := tx.Exec(ctx, `INSERT INTO item_prices (item_id, price_date, price)
			SELECT $1, d, v FROM unnest($2::date[], $3::int[]) AS t(d, v) ON CONFLICT (item_id, price_date) DO NOTHING`,
			id, dates, vals)
		if err != nil {
			return nil, fmt.Errorf("item_prices: %w", err)
		}
		res["DB item_prices 追加"] += int(tag.RowsAffected())
		res["DB item_prices 重複(同一日)/既存"] += len(it.prices) - int(tag.RowsAffected())
	}

	for _, t := range tags {
		var id string
		err := tx.QueryRow(ctx, `INSERT INTO tags (user_id, name, created_at) VALUES ($1,$2,$3)
			ON CONFLICT (user_id, name) DO NOTHING RETURNING id`, uid[t.owner], t.name, t.created).Scan(&id)
		if err == pgx.ErrNoRows {
			res["DB tags 既存"]++
			err = tx.QueryRow(ctx, `SELECT id FROM tags WHERE user_id=$1 AND name=$2`, uid[t.owner], t.name).Scan(&id)
		} else if err == nil {
			res["DB tags 追加"]++
		}
		if err != nil {
			return nil, fmt.Errorf("tags: %w", err)
		}
		for _, fsItem := range t.items {
			pgItem, ok := iid[fsItem]
			if !ok {
				res["tag の itemRefs が移行対象外 (スキップ)"]++
				continue
			}
			ct, err := tx.Exec(ctx, `INSERT INTO item_tags (item_id, tag_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, pgItem, id)
			if err != nil {
				return nil, fmt.Errorf("item_tags: %w", err)
			}
			res["DB item_tags 追加"] += int(ct.RowsAffected())
		}
	}
	// 最終件数 (DB 全体)
	for _, q := range []string{"users", "items", "item_prices", "tags", "item_tags"} {
		var n int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+q).Scan(&n); err != nil {
			return nil, err
		}
		res["DB 合計 "+q] = n
	}
	if apply {
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
	}
	_ = byFS
	return res, nil
}
