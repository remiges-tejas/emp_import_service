//go:build ignore

package main

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

var headers = []string{
	"first_name", "last_name", "company_name", "address",
	"city", "county", "postal", "phone", "email", "web",
}

func newFile(hdrs []string) *excelize.File {
	f := excelize.NewFile()
	for i, h := range hdrs {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sheet1", cell, h)
	}
	return f
}

func addRow(f *excelize.File, rowNum int, values []string) {
	for i, v := range values {
		cell, _ := excelize.CoordinatesToCellName(i+1, rowNum)
		f.SetCellValue("Sheet1", cell, v)
	}
}

func validRow(i int) []string {
	return []string{
		fmt.Sprintf("First%d", i),
		fmt.Sprintf("Last%d", i),
		fmt.Sprintf("Company %d Ltd", i),
		fmt.Sprintf("%d Business Park", i),
		"London", "Greater London",
		fmt.Sprintf("EC%d 1AA", i%99+1),
		fmt.Sprintf("020-%04d-%04d", i, i*2),
		fmt.Sprintf("user%d@batch%d.com", i, i),
		fmt.Sprintf("http://company%d.com", i),
	}
}

func save(f *excelize.File, name string) {
	if err := f.SaveAs("testdata/" + name); err != nil {
		panic(err)
	}
	fmt.Println("created:", name)
}

func main() {
	// ── Parse / header validation ─────────────────────────────────────────────

	// 1. valid_small.xlsx — 5 clean rows, happy path
	{
		f := newFile(headers)
		rows := [][]string{
			{"Alice", "Smith", "Acme Corp", "1 Main St", "London", "Greater London", "EC1A 1BB", "020-1234-5678", "alice@acme.com", "http://acme.com"},
			{"Bob", "Jones", "Beta Ltd", "2 High St", "Manchester", "Lancashire", "M1 1AE", "0161-222-3333", "bob@beta.co.uk", "http://beta.co.uk"},
			{"Carol", "White", "Gamma Inc", "3 Park Rd", "Birmingham", "West Midlands", "B1 1BB", "0121-444-5555", "carol@gamma.com", "http://gamma.com"},
			{"David", "Brown", "Delta Plc", "4 Queen St", "Leeds", "Yorkshire", "LS1 1AB", "0113-666-7777", "david@delta.com", "http://delta.com"},
			{"Eve", "Taylor", "Epsilon Co", "5 King Ave", "Bristol", "Avon", "BS1 1AA", "0117-888-9999", "eve@epsilon.com", "http://epsilon.com"},
		}
		for i, r := range rows {
			addRow(f, i+2, r)
		}
		save(f, "valid_small.xlsx")
	}

	// 2. missing_headers.xlsx — wrong column names → validateHeaders fails
	{
		f := newFile([]string{"fname", "lname", "company", "addr", "city", "county", "postal", "phone", "email", "web"})
		addRow(f, 2, []string{"Alice", "Smith", "Acme", "1 Main St", "London", "London", "EC1A", "020-111", "a@b.com", "http://a.com"})
		save(f, "missing_headers.xlsx")
	}

	// 3. too_few_columns.xlsx — fewer than 10 headers → validateHeaders fails
	{
		f := newFile([]string{"first_name", "last_name", "company_name"})
		addRow(f, 2, []string{"Alice", "Smith", "Acme"})
		save(f, "too_few_columns.xlsx")
	}

	// 4. no_data_rows.xlsx — header only, no data rows → "file has no data rows"
	{
		f := newFile(headers)
		save(f, "no_data_rows.xlsx")
	}

	// 5. wrong_header_order.xlsx — first two columns swapped → validateHeaders fails
	{
		f := newFile([]string{"last_name", "first_name", "company_name", "address", "city", "county", "postal", "phone", "email", "web"})
		addRow(f, 2, []string{"Smith", "Alice", "Acme", "1 St", "London", "London", "EC1A", "020-1", "a@b.com", "http://a.com"})
		save(f, "wrong_header_order.xlsx")
	}

	// ── Row-level validation (parseRow) ───────────────────────────────────────

	// 6. missing_required_fields.xlsx — blank first_name / last_name → rows skipped
	{
		f := newFile(headers)
		addRow(f, 2, []string{"", "Smith", "Acme", "1 St", "London", "London", "EC1A", "020", "miss1@t.com", "http://t.com"})  // no first_name
		addRow(f, 3, []string{"Alice", "", "Acme", "1 St", "London", "London", "EC1A", "020", "miss2@t.com", "http://t.com"})  // no last_name
		addRow(f, 4, []string{"", "", "Acme", "1 St", "London", "London", "EC1A", "020", "miss3@t.com", "http://t.com"})       // both missing
		addRow(f, 5, []string{"Valid", "Person", "Co", "1 St", "City", "County", "PC1", "010", "valid@t.com", "http://t.com"}) // valid — 1 inserted
		save(f, "missing_required_fields.xlsx")
	}

	// 7. whitespace_only_fields.xlsx — spaces in required fields trimmed to "" → rows skipped
	{
		f := newFile(headers)
		addRow(f, 2, []string{"   ", "Smith", "Acme", "1 St", "London", "London", "EC1A", "020", "ws1@t.com", "http://t.com"})
		addRow(f, 3, []string{"Alice", "   ", "Acme", "1 St", "London", "London", "EC1A", "020", "ws2@t.com", "http://t.com"})
		addRow(f, 4, []string{"Good", "Row", "Co", "1 St", "City", "County", "PC1", "010", "ws3@t.com", "http://t.com"}) // valid
		save(f, "whitespace_only_fields.xlsx")
	}

	// 8. oversized_fields.xlsx — required fields over limit → row skipped; optional fields truncated silently
	{
		f := newFile(headers)
		addRow(f, 2, []string{strings.Repeat("A", 101), "Smith", "Acme", "1 St", "City", "County", "PC1", "010", "os1@t.com", "http://t.com"})            // first_name >100 → skipped
		addRow(f, 3, []string{"Alice", strings.Repeat("B", 101), "Acme", "1 St", "City", "County", "PC1", "010", "os2@t.com", "http://t.com"})             // last_name >100 → skipped
		addRow(f, 4, []string{"Carol", "White", "Acme", "1 St", "City", "County", "PC1", "010", strings.Repeat("x", 190) + "@b.com", "http://t.com"})      // email >200 → skipped
		addRow(f, 5, []string{"Dave", "Black", strings.Repeat("C", 250), "1 St", "City", "County", "PC1", "010", "os4@t.com", "http://t.com"})             // company_name >200 → truncated, inserted
		addRow(f, 6, []string{"Eve", "Green", "Co", strings.Repeat("D", 310), "City", "County", "PC1", "010", "os5@t.com", "http://t.com"})                // address >300 → truncated, inserted
		save(f, "oversized_fields.xlsx")
	}

	// 9. all_rows_invalid.xlsx — every row skipped in parseRow → 0 params → job completes with total=0, processed=0
	{
		f := newFile(headers)
		for i := 2; i <= 10; i++ {
			addRow(f, i, []string{"", "", "Co", "1 St", "City", "County", "PC1", "010", fmt.Sprintf("allbad%d@t.com", i), "http://t.com"})
		}
		save(f, "all_rows_invalid.xlsx")
	}

	// 10. mixed_valid_invalid.xlsx — valid and skipped rows interleaved → partial insert
	{
		f := newFile(headers)
		addRow(f, 2, []string{"Alice", "Smith", "Acme", "1 St", "London", "London", "EC1A", "020", "mix1@t.com", "http://t.com"}) // valid
		addRow(f, 3, []string{"", "Jones", "Beta", "2 St", "Leeds", "Yorks", "LS1", "011", "mix2@t.com", "http://t.com"})          // skipped
		addRow(f, 4, []string{"Carol", "White", "Gamma", "3 St", "Bristol", "Avon", "BS1", "011", "mix3@t.com", "http://t.com"})   // valid
		addRow(f, 5, []string{"David", "", "Delta", "4 St", "Bath", "Somerset", "BA1", "012", "mix4@t.com", "http://t.com"})        // skipped
		addRow(f, 6, []string{"Eve", "Taylor", "Eps", "5 St", "Oxford", "Oxon", "OX1", "018", "mix5@t.com", "http://t.com"})       // valid
		save(f, "mixed_valid_invalid.xlsx")
	}

	// ── Chunk boundary (chunkSize = 100) ──────────────────────────────────────

	// 11. chunk_exact_100.xlsx — exactly 1 full chunk
	{
		f := newFile(headers)
		for i := 1; i <= 100; i++ {
			addRow(f, i+1, validRow(1000+i))
		}
		save(f, "chunk_exact_100.xlsx")
	}

	// 12. chunk_101.xlsx — 1 full chunk + 1 remainder row
	{
		f := newFile(headers)
		for i := 1; i <= 101; i++ {
			addRow(f, i+1, validRow(2000+i))
		}
		save(f, "chunk_101.xlsx")
	}

	// 13. chunk_exact_200.xlsx — exactly 2 full chunks
	{
		f := newFile(headers)
		for i := 1; i <= 200; i++ {
			addRow(f, i+1, validRow(3000+i))
		}
		save(f, "chunk_exact_200.xlsx")
	}

	// 14. chunk_201.xlsx — 2 full chunks + 1 remainder
	{
		f := newFile(headers)
		for i := 1; i <= 201; i++ {
			addRow(f, i+1, validRow(4000+i))
		}
		save(f, "chunk_201.xlsx")
	}

	// 15. single_row.xlsx — minimum: 1 valid data row
	{
		f := newFile(headers)
		addRow(f, 2, validRow(9001))
		save(f, "single_row.xlsx")
	}

	// ── Idempotency / INSERT IGNORE ───────────────────────────────────────────

	// 16. duplicate_emails_within_file.xlsx — same email 5× in one chunk → only 1 inserted
	{
		f := newFile(headers)
		for i := 1; i <= 5; i++ {
			addRow(f, i+1, []string{
				fmt.Sprintf("Dup%d", i), "User", "Co", "1 St", "City", "County", "PC1", "010",
				"dup-within@same.com",
				"http://t.com",
			})
		}
		save(f, "duplicate_emails_within_file.xlsx")
	}

	// 17. duplicate_emails_across_chunks.xlsx — 150 rows all same email → spans 2 chunks, only 1 inserted total
	{
		f := newFile(headers)
		for i := 1; i <= 150; i++ {
			addRow(f, i+1, []string{
				fmt.Sprintf("Cross%d", i), "Dup", "Co", "1 St", "City", "County", "PC1", "010",
				"dup-cross@same.com",
				"http://t.com",
			})
		}
		save(f, "duplicate_emails_across_chunks.xlsx")
	}

	// 18. idempotent_reimport.xlsx — same 5 rows as valid_small.xlsx; re-uploading should result in 0 new inserts
	{
		f := newFile(headers)
		rows := [][]string{
			{"Alice", "Smith", "Acme Corp", "1 Main St", "London", "Greater London", "EC1A 1BB", "020-1234-5678", "alice@acme.com", "http://acme.com"},
			{"Bob", "Jones", "Beta Ltd", "2 High St", "Manchester", "Lancashire", "M1 1AE", "0161-222-3333", "bob@beta.co.uk", "http://beta.co.uk"},
			{"Carol", "White", "Gamma Inc", "3 Park Rd", "Birmingham", "West Midlands", "B1 1BB", "0121-444-5555", "carol@gamma.com", "http://gamma.com"},
			{"David", "Brown", "Delta Plc", "4 Queen St", "Leeds", "Yorkshire", "LS1 1AB", "0113-666-7777", "david@delta.com", "http://delta.com"},
			{"Eve", "Taylor", "Epsilon Co", "5 King Ave", "Bristol", "Avon", "BS1 1AA", "0117-888-9999", "eve@epsilon.com", "http://epsilon.com"},
		}
		for i, r := range rows {
			addRow(f, i+2, r)
		}
		save(f, "idempotent_reimport.xlsx")
	}

	// ── Resume / large files ──────────────────────────────────────────────────

	// 19. valid_large.xlsx — 500 rows across 5 chunks, for interrupt testing
	{
		f := newFile(headers)
		for i := 1; i <= 500; i++ {
			addRow(f, i+1, validRow(5000+i))
		}
		save(f, "valid_large.xlsx")
	}

	// 20. resume_1000.xlsx — 1000 rows across 10 chunks, full resume cycle test
	{
		f := newFile(headers)
		for i := 1; i <= 1000; i++ {
			addRow(f, i+1, validRow(6000+i))
		}
		save(f, "resume_1000.xlsx")
	}

	// ── Multi-sheet ───────────────────────────────────────────────────────────

	// 21. multi_sheet.xlsx — valid data only on Sheet2; Sheet1 has headers but no rows → 0 inserted
	{
		f := newFile(headers)
		f.NewSheet("Sheet2")
		for i, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue("Sheet2", cell, h)
		}
		for i := 1; i <= 3; i++ {
			r := validRow(7000 + i)
			for j, v := range r {
				cell, _ := excelize.CoordinatesToCellName(j+1, i+1)
				f.SetCellValue("Sheet2", cell, v)
			}
		}
		save(f, "multi_sheet.xlsx")
	}

	// ── Unicode / special characters ─────────────────────────────────────────

	// 22. unicode_names.xlsx — accents, CJK, Arabic, emoji-adjacent → all valid, should insert
	{
		f := newFile(headers)
		addRow(f, 2, []string{"Ångström", "Müller", "Björk AB", "1 St", "Stockholm", "Stockholm", "111 22", "08-111", "angstrom@se.com", "http://se.com"})
		addRow(f, 3, []string{"张", "伟", "北京科技有限公司", "北京市朝阳区", "北京", "朝阳区", "100020", "010-1234", "zhang@cn.com", "http://cn.com"})
		addRow(f, 4, []string{"محمد", "علي", "شركة المستقبل", "شارع الملك", "الرياض", "الرياض", "12211", "011-111", "ali@sa.com", "http://sa.com"})
		addRow(f, 5, []string{"Ñoño", "García", "Café España S.L.", "Calle Mayor 1", "Madrid", "Madrid", "28001", "91-111", "nono@es.com", "http://es.com"})
		save(f, "unicode_names.xlsx")
	}

	fmt.Println("\nAll test files created in testdata/")
}
