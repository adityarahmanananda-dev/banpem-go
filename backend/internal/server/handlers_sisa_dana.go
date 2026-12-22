package server

import (
	"net/http"

	"ebku/internal/money"
	"ebku/internal/store"
)

type setorSisaDanaFormView struct {
	baseView
	Tanggal string
	NTBN    string
	NTPN    string
	Uraian  string
	Nominal int64
	SetorID int64
	IsEdit  bool
}

func setorSisaDanaURL(id int64) string {
	return "/bantuan/" + i64s(id) + "/setor-sisa-dana"
}

func setorSisaDanaTambahURL(id int64) string {
	return "/bantuan/" + i64s(id) + "/setor-sisa-dana/tambah"
}

func setorSisaDanaEditURL(id, sid int64) string {
	return "/bantuan/" + i64s(id) + "/setor-sisa-dana/edit/" + i64s(sid)
}

func (s *Server) handleSetorSisaDana(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	b, err := s.Store.GetBantuan(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	list, err := s.Store.ListSetorSisaDana(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, setorSisaDanaURL(id))
		return
	}
	ft, fm := s.getFlash(w, r)
	data := struct {
		baseView
		Items []store.SetorSisaDana
		Total int64
	}{
		baseView: baseView{Title: "Setor Sisa Dana", Active: "setor-sisa-dana", FlashType: ft, FlashMsg: fm,
			Bantuan: &b, Summary: s.summary(r.Context(), id, &b), Q: map[string]string{}},
		Items: list, Total: s.Store.TotalSetorSisaDana(r.Context(), id),
	}
	s.render(w, r, "setor_sisa_dana.html", data)
}

func (s *Server) handleSetorSisaDanaTambahGet(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	b, err := s.Store.GetBantuan(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	ft, fm := s.getFlash(w, r)
	v := &setorSisaDanaFormView{
		baseView: baseView{Title: "Tambah Setor Sisa Dana", Active: "setor-sisa-dana", FlashType: ft, FlashMsg: fm,
			Bantuan: &b, Summary: s.summary(r.Context(), id, &b), Q: map[string]string{}},
		Tanggal: store.TodayString(),
	}
	s.render(w, r, "setor_sisa_dana_form.html", v)
}

func parseSetorSisaDanaForm(r *http.Request) (store.SetorSisaDanaInput, error) {
	id, err := pathID(r, "id")
	if err != nil {
		return store.SetorSisaDanaInput{}, err
	}
	tgl, err := store.ParseDateStrict(formStr(r, "tanggal"))
	if err != nil {
		return store.SetorSisaDanaInput{}, err
	}
	nominal, err := money.ParsePositive(formStr(r, "nominal"))
	if err != nil {
		return store.SetorSisaDanaInput{}, err
	}
	return store.SetorSisaDanaInput{
		BantuanID: id,
		Tanggal:   tgl,
		NTBN:      formStr(r, "ntbn"),
		NTPN:      formStr(r, "ntpn"),
		Uraian:    formStr(r, "uraian"),
		Nominal:   nominal,
	}, nil
}

func (s *Server) handleSetorSisaDanaTambahPost(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	in, err := parseSetorSisaDanaForm(r)
	if err != nil {
		s.fail(w, r, err, setorSisaDanaTambahURL(id))
		return
	}
	sid, err := s.Store.CreateSetorSisaDana(r.Context(), in)
	if err != nil {
		s.fail(w, r, err, setorSisaDanaTambahURL(id))
		return
	}
	s.audit(r, &id, "create", "setor_sisa_dana", &sid, map[string]any{"nominal": in.Nominal})
	s.setFlash(w, "success", "Setoran sisa dana berhasil disimpan.")
	s.redirect(w, r, setorSisaDanaURL(id))
}

func (s *Server) handleSetorSisaDanaEditGet(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	sid, err := pathID(r, "sid")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	b, err := s.Store.GetBantuan(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	rec, err := s.Store.GetSetorSisaDana(r.Context(), id, sid)
	if err != nil {
		s.fail(w, r, err, setorSisaDanaURL(id))
		return
	}
	ft, fm := s.getFlash(w, r)
	v := &setorSisaDanaFormView{
		baseView: baseView{Title: "Edit Setor Sisa Dana", Active: "setor-sisa-dana", FlashType: ft, FlashMsg: fm,
			Bantuan: &b, Summary: s.summary(r.Context(), id, &b), Q: map[string]string{}},
		NTBN: rec.NTBN, NTPN: rec.NTPN, Uraian: rec.Uraian, Nominal: rec.Nominal,
		SetorID: sid, IsEdit: true,
	}
	if rec.Tanggal != nil {
		v.Tanggal = rec.Tanggal.Format("2006-01-02")
	}
	s.render(w, r, "setor_sisa_dana_form.html", v)
}

func (s *Server) handleSetorSisaDanaEditPost(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	sid, err := pathID(r, "sid")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	in, err := parseSetorSisaDanaForm(r)
	if err != nil {
		s.fail(w, r, err, setorSisaDanaEditURL(id, sid))
		return
	}
	if err := s.Store.UpdateSetorSisaDana(r.Context(), id, sid, in); err != nil {
		s.fail(w, r, err, setorSisaDanaEditURL(id, sid))
		return
	}
	s.audit(r, &id, "update", "setor_sisa_dana", &sid, map[string]any{"nominal": in.Nominal})
	s.setFlash(w, "success", "Setoran sisa dana berhasil diperbarui.")
	s.redirect(w, r, setorSisaDanaURL(id))
}

func (s *Server) handleSetorSisaDanaHapus(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	sid, err := pathID(r, "sid")
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	if err := s.Store.DeleteSetorSisaDana(r.Context(), id, sid); err != nil {
		s.fail(w, r, err, setorSisaDanaURL(id))
		return
	}
	s.audit(r, &id, "delete", "setor_sisa_dana", &sid, nil)
	s.setFlash(w, "success", "Setoran sisa dana berhasil dihapus.")
	s.redirect(w, r, setorSisaDanaURL(id))
}
