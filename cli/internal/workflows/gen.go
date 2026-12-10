package workflows

// Die Standard-Abläufe stehen im Leno Guide (leno-guide/workflows); go:embed
// liest nur Dateien innerhalb des Go-Moduls, deshalb bettet leno eine
// erzeugte Kopie ein (ADR-0007). TestStdCopy vergleicht beide.
//go:generate go run ./copystd
