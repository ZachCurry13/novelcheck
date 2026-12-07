package enrich

import "testing"

func TestLooksEnglish(t *testing.T) {
	de := "Calisa verbringt ihre Ferien im B&B ihrer Großtante, aber das Inn ist in einem miserablen Zustand und die Gäste verhalten sich seltsam. Sie nähert sich dem Sohn des Verwalters."
	en := "Calisa spends her holidays at her great-aunt's B&B, but the inn is in a sorry state and the guests behave strangely. She grows close to the son of the caretaker."
	es := "Calisa pasa sus vacaciones en el hostal de su tía abuela, pero la posada está en mal estado y los huéspedes se comportan de forma extraña."
	if LooksEnglish(de) || !LooksEnglish(en) || LooksEnglish(es) {
		t.Fatalf("de %v en %v es %v", LooksEnglish(de), LooksEnglish(en), LooksEnglish(es))
	}
}
