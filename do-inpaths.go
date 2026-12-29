package m5cli

import (
	"fmt"
	"io/fs"

	FU "github.com/fbaube/fileutils"
	L "github.com/fbaube/mlog"
	SU "github.com/fbaube/stringutils"
	"github.com/fbaube/cnty"
)

// InputPathItems is for gathering, expanding (directories),
// verifying, and loading files and directories specified 
// on the command line, and then [still true±] organising
// or flattening everything into one large array of
// [cnty.Contentity].
// 
// So, it contains paths, FSOs, and Contentities. 
//  - [NamedPaths] is an input slice of paths of files and
//    directories; a path to a file that ends with "/" (or
//    os.Sep) throws a panic 
//  - [NamedFileFSOs] is a slice of [fileutils.FSObject]
//    for files named e.g. on the CLI
//  - [NamedDirFSOs]  is a slice of [fileutils.FSObject]
//    for dirs  named e.g. on the CLI
//  - [NamedDirsCntyFSs] is a slice of [cnty.ContentityFS],
//    one per element of [NamedDirs]
//  - [AllContentities] is an output slice of [cnty.Contentity] that 
//    collects all Contentities (a) named by [NamedFileFSOs], and
//    (b) gathered by expanding [NamedDirs] and then walking
//    their [DirCntyFSs]
//  - Everything should implement interface [Errer]
//
// FIXME: Add NamedSymls
// . 
type InputPathObjex struct {
        NamedPaths []string    // copied from input arg 
	NamedFileFSOs []*FU.FSObject // was: env.Infiles
	NamedDirrFSOs []*FU.FSObject // was: env.Indirs
	NamedMiscFSOs []*FU.FSObject // new 
	NamedDirsCntyFSs []*cnty.ContentityFS // was: env.InDirFSs
	AllContentities []*cnty.Contentity
}

func (p *InputPathObjex) String() string {
     	return fmt.Sprintf("paths:%d files:%d " +
	       "dirs:%d miscs:%d dirFSs:%d allCntys:%d",
	       len(p.NamedPaths), len(p.NamedFileFSOs), len(p.NamedDirrFSOs),
	       len(p.NamedMiscFSOs), len(p.NamedDirsCntyFSs), len(p.AllContentities))
}

// DoInpaths processes a list of paths of any type - files, directories,
// symlinks, "other". Its processing is pretty straightforward: 
//  - Use input []string to generate []FSObject
//  - Use FSObject.IsDir (and other funcs) to append each 
//    FSObject to the correct slice: files, dirrs, miscs 
//  - Check each for errors, via the Errer in each FSObject 
//  - Resolve symlinks, appending them to files or dirrs, 
//    but keep them sandboxed by using [os.Root]
// .
func DoInpaths(inPaths []string) *InputPathObjex {

    var pIPO *InputPathObjex // return value 
	var path string
	var pFSO *FU.FSObject
	var i, errct int
	var inPathObjex []*FU.FSObject // temp

	pIPO = new(InputPathObjex)
	pIPO.NamedFileFSOs = make ([]*FU.FSObject, 0)
	pIPO.NamedDirrFSOs = make ([]*FU.FSObject, 0)
	pIPO.NamedMiscFSOs = make ([]*FU.FSObject, 0)
	inPathObjex = make ([]*FU.FSObject, 0)

    // ===================================
    //  Examine all input paths, and make
    //   FSOs, and append to proper lists.
    // ===================================
	for i, path = range inPaths {
	        L.L.Debug("doinpaths[%02d]: " + path, i)
        // This FSO will be created using an abs FP 
		pFSO := FU.NewFSObject(path)
		inPathObjex = append(inPathObjex, pFSO)
		// ERROR? 
		if pFSO.HasError() {
		   errct++
		   pFSO.SetError(&fs.PathError{
		   	Op: "NewFSObject", Path: path, Err: pFSO.GetError() })
		   L.L.Error(pFSO.Error() + ": " + path)
		 }
	}	
	L.L.Info("%d input path(s) had %d error(s)", len(inPaths), errct)
	
	L.L.Warning(SU.Rfg(SU.Ybg("=== CLI INPATH(S) & F/S ITEM(S) ===")))
	for i, pFSO = range inPathObjex {
	        if pFSO.HasError() { continue }
        // Here we try to get it rel to CWD or home dir
		path = SU.Tildotted(pFSO.Filepaths.AbsFP)
		var msg, sNote string
		msg = fmt.Sprintf("[%d]<%s>", i, path)

		// REGULAR FILE?
		if pFSO.IsFile() {
		     pIPO.NamedFileFSOs = append(pIPO.NamedFileFSOs, pFSO)
		} else
		// DIRECTORY?
		if pFSO.IsDir() {
		     pIPO.NamedDirrFSOs = append(pIPO.NamedDirrFSOs, pFSO)
		     sNote = "to process recursively"
		} else
		// SYMLINK?
		if pFSO.IsSymlink() {
		  // Should not happen! Cos we use Stat not Lstat
		     panic("path-clxn-00 FU.FSO_type_SYML") /*
		     pIPO.NamedMiscFSOs = append(pIPO.NamedDirrFSOs, pFSO)
		     symlS, symlE := 
		     sNote = "processing is TBD" */
		  // Now this is where it gets tricky. We may or 
		  // may not want to follow a symlink, but we can 
		  // use funcs EvalSymlink & IsLocal, and os.Root.
		  // And, anything besides symlinks, fuggeddabouddit.
		  // FIXME: For now, we just attach any¨of
		  // these (incl.  symlinks) to NamedMiscFSOs.
		 } else { 
		     pIPO.NamedMiscFSOs = append(pIPO.NamedMiscFSOs, pFSO)
		     sNote = "[TODO: check CLI symlink flag]"
		 }
		L.L.Info(msg + ": " + string(pFSO.Flags.FSOtype()) + sNote)
	}
	L.L.Info("DoInpaths OUT: " + pIPO.String())
	L.L.Okay("Summary: Detected %d files, %d dirs, %d other",
		len(pIPO.NamedFileFSOs), len(pIPO.NamedDirrFSOs), len(pIPO.NamedMiscFSOs))
	// if len(inPathObjex) == 1 {
	//	env.IsSingleFile = true
	// }
	return pIPO
}
