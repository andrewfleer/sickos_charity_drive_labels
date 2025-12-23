package main

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/jung-kurt/gofpdf"

	_ "github.com/lib/pq"
)

var db *sql.DB

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "postgres"
	dbname   = "sickoscommittee"
)

func main() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		panic(err)
	}
	fmt.Println("Connected to the database successfully!")

	records, err := listRecords(db)
	if err != nil {
		panic(err)
	}

	addresses, err := convertToAddress(records)
	if err != nil {
		panic(err)
	}

	err = makePdf(addresses)
	if err != nil {
		panic(err)
	}
}

func convertToAddress(records []Record) ([]Address, error) {
	var addresses []Address
	for _, record := range records {
		address := Address{
			Name:     record.Name.String,
			Address1: record.Address1.String,
			City:     record.City.String,
			State:    record.State.String,
			Zip:      record.Zip.String,
		}

		if record.Address2.Valid {
			address.Address2 = record.Address2.String
		}

		addresses = append(addresses, address)

	}

	return addresses, nil
}

type Record struct {
	ID       uuid.UUID
	Name     sql.NullString
	Address1 sql.NullString
	Address2 sql.NullString
	City     sql.NullString
	State    sql.NullString
	Zip      sql.NullString
	Country  sql.NullString
	Email    sql.NullString
	Amount   float64
	Verified bool
	Sent     bool
}

type Address struct {
	Name     string
	Address1 string
	Address2 string
	City     string
	State    string
	Zip      string
}

func listRecords(db *sql.DB) ([]Record, error) {
	var records []Record
	rows, err := db.Query("SELECT id, name, address1, address2, city, state, zip_code, country, email_address, verified, sent FROM charity_drive")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var r Record
		err := rows.Scan(&r.ID, &r.Name, &r.Address1, &r.Address2, &r.City, &r.State, &r.Zip, &r.Country, &r.Email, &r.Verified, &r.Sent)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return records, nil

}

func makePdf(addresses []Address) error {

	pdf := gofpdf.New("P", "in", "Letter", "")
	pdf.SetMargins(0, 0, 0)
	pdf.SetAutoPageBreak(false, 0)

	labelWidth := 4.0
	labelHeight := 3.33
	cols := 2
	rows := 3
	labelsPerPage := cols * rows

	leftMargin := 0.15625
	topMargin := 0.5
	horizGap := 0.1875
	vertGap := 0.0

	sickosPOBox := Address{
		Name:     "Sickos Committee LLC",
		Address1: "12790 FM 1560 N",
		Address2: "Box 1701",
		City:     "Helotes",
		State:    "TX",
		Zip:      "78023",
	}

	// Calculate number of pages needed
	numLabels := len(addresses)
	numPages := (numLabels + labelsPerPage - 1) / labelsPerPage

	labelIndex := 0
	for page := 0; page < numPages; page++ {
		pdf.AddPage()

		// Determine how many labels to print on this page
		labelsOnThisPage := labelsPerPage
		if page == numPages-1 {
			remaining := numLabels - (page * labelsPerPage)
			if remaining < labelsPerPage {
				labelsOnThisPage = remaining
			}
		}

		// Draw labels
		for i := 0; i < labelsOnThisPage; i++ {
			row := i / cols
			col := i % cols

			x := leftMargin + float64(col)*(labelWidth+horizGap)
			y := topMargin + float64(row)*(labelHeight+vertGap)
			drawLabel(pdf, x, y, labelWidth, labelHeight, sickosPOBox, addresses[labelIndex])
			labelIndex++
		}
	}

	// Save the PDF to a file
	err := pdf.OutputFileAndClose("labels.pdf")
	if err != nil {
		return err
	}
	fmt.Println("PDF generated successfully!")
	return nil
}

func drawLabel(pdf *gofpdf.Fpdf, x, y, width, height float64, from, to Address) {
	pdf.SetDrawColor(200, 200, 200)
	pdf.Rect(x, y, width, height, "D")

	// FROM address in upper left
	fromX := x + 0.15
	fromY := y + 0.15
	drawAddress(pdf, fromX, fromY, from, 6)

	// TO address in center
	toX := x + (width / 2)
	toY := y + (height / 2) - 0.35
	drawAddressCentered(pdf, toX, toY, to, 9)
}

func drawAddress(pdf *gofpdf.Fpdf, x, y float64, addr Address, fontSize float64) {
	pdf.SetFont("Arial", "", fontSize)
	pdf.SetXY(x, y)

	lineHeight := fontSize / 72.0 * 1.2

	pdf.SetXY(x, y)
	pdf.Cell(0, lineHeight, addr.Name)

	y += lineHeight
	pdf.SetXY(x, y)
	pdf.Cell(0, lineHeight, addr.Address1)

	if addr.Address2 != "" {
		y += lineHeight
		pdf.SetXY(x, y)
		pdf.Cell(0, lineHeight, addr.Address2)
	}

	y += lineHeight
	pdf.SetXY(x, y)
	cityStateZip := fmt.Sprintf("%s, %s %s", addr.City, addr.State, addr.Zip)
	pdf.Cell(0, lineHeight, cityStateZip)
}

func drawAddressCentered(pdf *gofpdf.Fpdf, centerX, startY float64, addr Address, fontSize float64) {
	pdf.SetFont("Arial", "B", fontSize)
	lineHeight := fontSize / 72.0 * 1.2

	lines := []string{
		addr.Name,
		addr.Address1,
	}

	if addr.Address2 != "" {
		lines = append(lines, addr.Address2)
	}

	cityStateZip := fmt.Sprintf("%s, %s %s", addr.City, addr.State, addr.Zip)
	lines = append(lines, cityStateZip)

	y := startY
	for _, line := range lines {
		width := pdf.GetStringWidth(line)
		x := centerX - (width / 2)
		pdf.SetXY(x, y)
		pdf.Cell(width, lineHeight, line)
		y += lineHeight
	}
}

/*
	// Create new PDF document
	pdf := fpdf.New("L", "mm", "Letter", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "", 12)

	// Define label dimensions
	const (
		labelWidth  = 215.9 // mm
		labelHeight = 139.7 // mm
		marginLeft  = 4.0   // mm
		marginTop   = 12.7  // mm
		colSpacing  = 4.0   // mm (approximate, adjust for your specific labels)
		rowSpacing  = 0.0   // mm (labels touch vertically)
		colsPerPage = 2
		rowsPerPage = 1
	)

	sickosPOBox := Address{
		Name:     "Sickos Committee LLC",
		Address1: "12790 FM 1560 N",
		Address2: "Box 1701",
		City:     "Helotes",
		State:    "TX",
		Zip:      "78023",
	}

	// Loop through addresses and add labels to PDF
	for i, address := range addresses {
		col := i % colsPerPage
		row := (i / colsPerPage) % rowsPerPage

		// Calculate X and Y coordinates
		x := marginLeft + float64(col)*(labelWidth+colSpacing)
		y := marginTop + float64(row)*(labelHeight+rowSpacing)

		// If a new page is needed
		if i > 0 && i%(colsPerPage*rowsPerPage) == 0 {
			pdf.AddPage()
		}

		// Set the current position
		pdf.SetXY(x, y)

		// Format and print the address
		var addressText string
		if len(address.Address2) > 0 {
			addressText = fmt.Sprintf("%s\n%s\n%s\n%s, %s %s", address.Name, address.Address1, address.Address2, address.City, address.State, address.Zip)
		} else {
			addressText = fmt.Sprintf("%s\n%s\n%s, %s %s", address.Name, address.Address1, address.City, address.State, address.Zip)
		}
		// Use MultiCell for multi-line text within the label boundaries
		pdf.MultiCell(labelWidth, 20, addressText, "1", "C", false)
	}

	// Save the PDF to a file
	err := pdf.OutputFileAndClose("labels.pdf")
	if err != nil {
		return err
	}
	fmt.Println("PDF generated successfully!")
	return nil
*/
