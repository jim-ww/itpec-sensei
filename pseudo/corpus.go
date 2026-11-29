package pseudo

import "embed"

// ExamPrograms holds transcriptions of real FE-B programs (testdata/*.pseudo),
// each with the correct answer filled in. Generated questions are compared
// against them so they don't copy a real program.
//
//go:embed testdata/*.pseudo
var ExamPrograms embed.FS
