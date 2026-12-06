package api

import "testing"

func TestMapExcelRowsSparseCellsUseColumnReferences(t *testing.T) {
	workbook := excelWorkbook{sheets: []excelSheet{{rows: []excelRow{
		{number: 1, cells: []excelCell{{ref: "A1", value: "full_name"}, {ref: "B1", value: "employee_id_number"}, {ref: "C1", value: "hire_date"}, {ref: "D1", value: "phone"}, {ref: "E1", value: "date_of_birth"}, {ref: "AA1", value: "national_id"}}},
		{number: 2, cells: []excelCell{{ref: "A2", value: "Example"}, {ref: "B2", value: "E1"}, {ref: "C2", value: "2026-01-01"}, {ref: "AA2", value: "identity"}}},
	}}}}
	rows, err := mapExcelRows(workbook, []string{"full_name", "employee_id_number", "hire_date", "phone", "date_of_birth", "national_id"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0]["phone"] != "" || rows[0]["date_of_birth"] != "" || rows[0]["national_id"] != "identity" {
		t.Fatalf("sparse columns mapped incorrectly: %#v", rows)
	}
}
