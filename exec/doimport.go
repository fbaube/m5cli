package exec

import (
	"fmt"
	"time"
	"database/sql"
	DRS "github.com/fbaube/datarepo/sqlite"
	"github.com/fbaube/oid"
	"github.com/fbaube/cnty"
	"github.com/fbaube/m5db"
	L "github.com/fbaube/mlog" 
)

// SimpleRepo is stored in struct [appenv].
func ImportBatchIntoDB(pSR *DRS.SqliteRepo,
     InputContentities []*cnty.Contentity) error {

	var err, e error
	L.L.Info("Starting import batch...")
	// =====================
	//  START A TRANSACTION
	// =====================
	var Tx *sql.Tx
	Tx,err  = pSR.Begin()
	if err != nil {
		L.L.Error("Exec.Begin.Tx failed: %w", err)
	}
	L.L.Info("TRANSACTION IS STARTED")
	var timeNow = time.Now().UTC().Format(time.RFC3339)
	// ===============================
	//    FIRST THE INBATCH
	//   So the batch number can be
	//  plugged into the Contentities 
	// ===============================
	pINB := new(m5db.InbatchRow)
	pINB.FilCt = len(InputContentities)
	pINB.Descr = "CLI import"
	// pINB.RelFP =
	// pINB.AnsFP =
	pINB.T_Cre, pINB.T_Imp = timeNow, timeNow
	var newInbatchOID oid.OID
    newInbatchOID = oid.NewV7("INB") 
	// newInbatchID, e = DRP.DoInsertGeneric(pSR, pINB)
	e = pSR.EngineUnique("Add", &newInbatchOID, pINB)
	if e != nil {
	     	println("DoImport: INSERT INBATCH failed")
		return fmt.Errorf("Exec.DoImport.inbatch failed: %w", e)
	}
	println("DoImport: INSERT INBATCH ID:", newInbatchOID.String())
	L.L.Okay("Exec.DoImport.inbatch: OK, ID: " + newInbatchOID.String())
	// ======================
	//  NOW THE CONTENTITIES
	// ======================
    var pMCF *cnty.Contentity
	for _, pMCF := range InputContentities {
		// Prepare a DB record for the File
		pMCF.T_Imp = timeNow
		pMCF.Udx_Contentity = oid.NewV7("CNT") // also was newCtyID
		// newCtyID, e = DRP.DoInsertGeneric(pSR, &pMCF.ContentityRow)
		e = pSR.EngineUnique(
			"Add", &pMCF.Udx_Contentity, &pMCF.ContentityRow)
		if e != nil {
			return cnty.WrapAsContentityError(e,
				"Exec.DoImport.InsCty", pMCF)
		}
		L.L.Info("Added file to import batch, OID: " +
                  pMCF.Udx_Contentity.String())
	}
	// =====================
	//  END THE TRANSACTION
	// =====================
	e = Tx.Commit() // pSR.Commit()
	
	if e != nil {
		return cnty.WrapAsContentityError(e,
			"commit txn to DB failed (cli.exec)", nil)
	}
	L.L.Okay("Batch imported OK: TRANSACTION SUCCEEDED")
	L.L.Okay("Exec.DoImport: insert'ed inbatch OK, ID: " + pMCF.Udx_Inbatch.String())

    var pNewInbRow = new(m5db.InbatchRow)
	e = pSR.EngineUnique("GET", &pMCF.Udx_Inbatch, pNewInbRow)
	if e != nil {
	   L.L.Error("SQL error for Get INB %d: %s/%w",
           pMCF.Udx_Inbatch.String(), e.Error(), e)
	} else if pNewInbRow.Udx_Inbatch.IsNil() {
	   L.L.Error("Just-added new INB not found: ID: " + pMCF.Udx_Inbatch.String())
	} else {
	   L.L.Okay("Just-added new INB found OK: ID: " + pMCF.Udx_Inbatch.String())
	}
	return nil
}
