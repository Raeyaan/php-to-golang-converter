package main

import (
	"encoding/json"
	"fmt"
	"slices"0
	"strings"
	"time"
)


type TCPDF struct {
	page float64 `json:"page"`
	n float64 `json:"n"`
	offsets []float64 `json:"offsets"`
	pageobjects [] `json:"pageobjects"`
	buffer string `json:"buffer"`
	pages []string `json:"pages"`
	state float64 `json:"state"`
	compress bool `json:"compress"`
	curOrientation string `json:"curorientation"`
	pagedim map[string]map[string][]float64 `json:"pagedim"`
	k float64 `json:"k"`
	fwPt float64 `json:"fwpt"`
	fhPt float64 `json:"fhpt"`
	wPt float64 `json:"wpt"`
	hPt float64 `json:"hpt"`
	w float64 `json:"w"`
	h float64 `json:"h"`
	lMargin float64 `json:"lmargin"`
	rMargin float64 `json:"rmargin"`
	clMargin float64 `json:"clmargin"`
	crMargin float64 `json:"crmargin"`
	tMargin float64 `json:"tmargin"`
	bMargin float64 `json:"bmargin"`
	cell_padding map[string]float64 `json:"cell_padding"`
	cell_margin map[string]float64 `json:"cell_margin"`
	x float64 `json:"x"`
	y float64 `json:"y"`
	lasth float64 `json:"lasth"`
	lineWidth float64 `json:"linewidth"`
	coreFonts map[string]string `json:"corefonts"`
	fonts  `json:"fonts"`
	fontFiles map[string]map[string]interface{} `json:"fontfiles"`
	diffs  `json:"diffs"`
	images  `json:"images"`
	svg_tag_depth float64 `json:"svg_tag_depth"`
	pageAnnots map[string][][]float64 `json:"pageannots"`
	links map[string][]float64 `json:"links"`
	fontFamily interface{} `json:"fontfamily"`
	fontStyle string `json:"fontstyle"`
	fontAscent float64 `json:"fontascent"`
	fontDescent float64 `json:"fontdescent"`
	underline bool `json:"underline"`
	overline bool `json:"overline"`
	currentFont map[string]map[string]interface{} `json:"currentfont"`
	fontSizePt float64 `json:"fontsizept"`
	fontSize float64 `json:"fontsize"`
	drawColor string `json:"drawcolor"`
	fillColor string `json:"fillcolor"`
	textColor string `json:"textcolor"`
	colorFlag bool `json:"colorflag"`
	autoPageBreak float64 `json:"autopagebreak"`
	pageBreakTrigger float64 `json:"pagebreaktrigger"`
	inHeader bool `json:"inheader"`
	inFooter bool `json:"infooter"`
	zoomMode interface{} `json:"zoommode"`
	layoutMode interface{} `json:"layoutmode"`
	docinfounicode bool `json:"docinfounicode"`
	title string `json:"title"`
	subject string `json:"subject"`
	author string `json:"author"`
	keywords string `json:"keywords"`
	creator string `json:"creator"`
	starting_page_number float64 `json:"starting_page_number"`
	img_rb_x float64 `json:"img_rb_x"`
	img_rb_y float64 `json:"img_rb_y"`
	imgscale float64 `json:"imgscale"`
	isunicode bool `json:"isunicode"`
	pDFVersion string `json:"pdfversion"`
	header_xobjid bool `json:"header_xobjid"`
	header_xobj_autoreset bool `json:"header_xobj_autoreset"`
	header_margin float64 `json:"header_margin"`
	footer_margin float64 `json:"footer_margin"`
	original_lMargin float64 `json:"original_lmargin"`
	original_rMargin float64 `json:"original_rmargin"`
	header_font map[int]interface{} `json:"header_font"`
	footer_font map[int]interface{} `json:"footer_font"`
	l interface{} `json:"l"`
	barcode bool `json:"barcode"`
	print_header bool `json:"print_header"`
	print_footer bool `json:"print_footer"`
	header_logo string `json:"header_logo"`
	header_logo_width float64 `json:"header_logo_width"`
	header_title string `json:"header_title"`
	header_string string `json:"header_string"`
	header_text_color interface{} `json:"header_text_color"`
	header_line_color interface{} `json:"header_line_color"`
	footer_text_color interface{} `json:"footer_text_color"`
	footer_line_color interface{} `json:"footer_line_color"`
	txtshadow map[string]interface{} `json:"txtshadow"`
	default_table_columns float64 `json:"default_table_columns"`
	hREF map[string]string `json:"href"`
	fontlist  `json:"fontlist"`
	fgcolor map[string]float64 `json:"fgcolor"`
	listordered []bool `json:"listordered"`
	listcount []float64 `json:"listcount"`
	listnum float64 `json:"listnum"`
	listindent float64 `json:"listindent"`
	listindentlevel float64 `json:"listindentlevel"`
	bgcolor map[string]float64 `json:"bgcolor"`
	tempfontsize float64 `json:"tempfontsize"`
	lispacer string `json:"lispacer"`
	encoding string `json:"encoding"`
	rtl bool `json:"rtl"`
	tmprtl bool `json:"tmprtl"`
	encrypted bool `json:"encrypted"`
	encryptdata map[string]map[string]string `json:"encryptdata"`
	last_enc_key string `json:"last_enc_key"`
	last_enc_key_c interface{} `json:"last_enc_key_c"`
	file_id string `json:"file_id"`
	hash_key interface{} `json:"hash_key"`
	outlines []map[string]interface{} `json:"outlines"`
	outlineRoot interface{} `json:"outlineroot"`
	javascript string `json:"javascript"`
	n_js string `json:"n_js"`
	linethrough bool `json:"linethrough"`
	ur map[string]interface{} `json:"ur"`
	dpi float64 `json:"dpi"`
	newpagegroup []float64 `json:"newpagegroup"`
	pagegroups []float64 `json:"pagegroups"`
	currpagegroup float64 `json:"currpagegroup"`
	extgstates []map[string]interface{} `json:"extgstates"`
	jpeg_quality float64 `json:"jpeg_quality"`
	cell_height_ratio float64 `json:"cell_height_ratio"`
	viewer_preferences interface{} `json:"viewer_preferences"`
	pageMode interface{} `json:"pagemode"`
	gradients map[string][]float64 `json:"gradients"`
	intmrk [] `json:"intmrk"`
	bordermrk [] `json:"bordermrk"`
	emptypagemrk [] `json:"emptypagemrk"`
	cntmrk [] `json:"cntmrk"`
	footerpos [] `json:"footerpos"`
	footerlen [] `json:"footerlen"`
	newline bool `json:"newline"`
	endlinex float64 `json:"endlinex"`
	linestyleWidth string `json:"linestylewidth"`
	linestyleCap string `json:"linestylecap"`
	linestyleJoin string `json:"linestylejoin"`
	linestyleDash string `json:"linestyledash"`
	openMarkedContent bool `json:"openmarkedcontent"`
	htmlvspace float64 `json:"htmlvspace"`
	spot_colors map[string]map[string]interface{} `json:"spot_colors"`
	lisymbol string `json:"lisymbol"`
	epsmarker string `json:"epsmarker"`
	transfmatrix [] `json:"transfmatrix"`
	transfmatrix_key float64 `json:"transfmatrix_key"`
	booklet bool `json:"booklet"`
	feps float64 `json:"feps"`
	tagvspaces  `json:"tagvspaces"`
	customlistindent float64 `json:"customlistindent"`
	opencell bool `json:"opencell"`
	embeddedfiles []map[string]interface{} `json:"embeddedfiles"`
	premode bool `json:"premode"`
	transfmrk [][]interface{} `json:"transfmrk"`
	htmlLinkColorArray []float64 `json:"htmllinkcolorarray"`
	htmlLinkFontStyle string `json:"htmllinkfontstyle"`
	numpages float64 `json:"numpages"`
	pagelen [] `json:"pagelen"`
	numimages float64 `json:"numimages"`
	imagekeys []string `json:"imagekeys"`
	bufferlen float64 `json:"bufferlen"`
	numfonts float64 `json:"numfonts"`
	fontkeys  `json:"fontkeys"`
	font_obj_ids map[string]float64 `json:"font_obj_ids"`
	pageopen []bool `json:"pageopen"`
	default_monospaced_font string `json:"default_monospaced_font"`
	objcopy interface{} `json:"objcopy"`
	cache_file_length  `json:"cache_file_length"`
	thead string `json:"thead"`
	theadMargins map[string]interface{} `json:"theadmargins"`
	sign bool `json:"sign"`
	signature_data map[string]interface{} `json:"signature_data"`
	signature_max_length float64 `json:"signature_max_length"`
	signature_appearance map[string]interface{} `json:"signature_appearance"`
	empty_signature_appearance  `json:"empty_signature_appearance"`
	tsa_timestamp bool `json:"tsa_timestamp"`
	tsa_data map[string]string `json:"tsa_data"`
	re_spaces string `json:"re_spaces"`
	re_space map[string]string `json:"re_space"`
	sig_obj_id float64 `json:"sig_obj_id"`
	page_obj_id  `json:"page_obj_id"`
	form_obj_id  `json:"form_obj_id"`
	default_form_prop map[string]interface{} `json:"default_form_prop"`
	js_objects []map[string]interface{} `json:"js_objects"`
	form_action string `json:"form_action"`
	form_enctype string `json:"form_enctype"`
	form_mode string `json:"form_mode"`
	annotation_fonts  `json:"annotation_fonts"`
	radiobutton_groups [][]interface{} `json:"radiobutton_groups"`
	radio_groups  `json:"radio_groups"`
	textindent float64 `json:"textindent"`
	start_transaction_page float64 `json:"start_transaction_page"`
	start_transaction_y float64 `json:"start_transaction_y"`
	inthead bool `json:"inthead"`
	columns []map[string][]float64 `json:"columns"`
	num_columns float64 `json:"num_columns"`
	current_column float64 `json:"current_column"`
	column_start_page float64 `json:"column_start_page"`
	maxselcol map[string]float64 `json:"maxselcol"`
	colxshift map[string]interface{} `json:"colxshift"`
	textrendermode float64 `json:"textrendermode"`
	textstrokewidth float64 `json:"textstrokewidth"`
	strokecolor map[string]float64 `json:"strokecolor"`
	pdfunit string `json:"pdfunit"`
	tocpage bool `json:"tocpage"`
	rasterize_vector_images bool `json:"rasterize_vector_images"`
	font_subsetting bool `json:"font_subsetting"`
	default_graphic_vars  `json:"default_graphic_vars"`
	xobjects map[string][]string `json:"xobjects"`
	inxobj bool `json:"inxobj"`
	xobjid string `json:"xobjid"`
	font_stretching float64 `json:"font_stretching"`
	font_spacing float64 `json:"font_spacing"`
	page_regions  `json:"page_regions"`
	check_page_regions bool `json:"check_page_regions"`
	pdflayers  `json:"pdflayers"`
	dests map[string][]float64 `json:"dests"`
	n_dests interface{} `json:"n_dests"`
	efnames []string `json:"efnames"`
	svgdir string `json:"svgdir"`
	svgunit string `json:"svgunit"`
	svggradients map[string][]float64 `json:"svggradients"`
	svggradientid float64 `json:"svggradientid"`
	svgdefsmode bool `json:"svgdefsmode"`
	svgdefs []map[string]map[string][]map[string]interface{} `json:"svgdefs"`
	svgclipmode bool `json:"svgclipmode"`
	svgclippaths [] `json:"svgclippaths"`
	svgcliptm [][]float64 `json:"svgcliptm"`
	svgclipid float64 `json:"svgclipid"`
	svgtext string `json:"svgtext"`
	svgtextmode map[string]interface{} `json:"svgtextmode"`
	svgstyles []map[string]interface{} `json:"svgstyles"`
	force_srgb bool `json:"force_srgb"`
	pdfa_mode bool `json:"pdfa_mode"`
	pdfa_version float64 `json:"pdfa_version"`
	doc_creation_timestamp interface{} `json:"doc_creation_timestamp"`
	doc_modification_timestamp interface{} `json:"doc_modification_timestamp"`
	custom_xmp string `json:"custom_xmp"`
	custom_xmp_rdf string `json:"custom_xmp_rdf"`
	overprint interface{} `json:"overprint"`
	alpha map[string]interface{} `json:"alpha"`
	page_boxes []string `json:"page_boxes"`
	tcpdflink bool `json:"tcpdflink"`
	gdgammacache map[string]float64 `json:"gdgammacache"`
	fileContentCache interface{} `json:"filecontentcache"`
	allowLocalFiles interface{} `json:"allowlocalfiles"`
	cleaned_ids  `json:"cleaned_ids"`
}

func (t *TCPDF) __construct(orientation string, unit string, format interface{}, unicode bool, encoding string, diskcache bool, pdfa interface{}) {
		var cpadding float64
	var margin float64
	orientation = "P"
	unit = "mm"
	format = "A4"
	unicode = true
	encoding = "UTF-8"
	diskcache = false
	pdfa = false
	// set file ID for trailer

	serformat := ternary(IsArray(format),json_encode(format),format)
	t.file_id = md5(getRandomSeed("TCPDF" + orientation + unit + serformat + encoding))
	t.hash_key = hash_hmac("sha256", getRandomSeed(t.file_id), getRandomSeed("TCPDF"), false)
	t.font_obj_ids = []interface{}{
	}
	t.page_obj_id = []interface{}{
	}
	t.form_obj_id = []interface{}{
	}
	// set pdf/a mode

	if pdfa != false {
				t.pdfa_mode = true
				t.pdfa_version = pdfa
				// 1 or 3
	} else {
				t.pdfa_mode = false
				t.force_srgb = false
				// set language direction
				t.rtl = false
				t.tmprtl = false
				// some checks
				t._dochecks()
				// initialization of properties
				t.isunicode = unicode
				t.page = 0
				t.transfmrk[0] = []interface{}{
				}
				t.pagedim = []interface{}{
				}
				t.n = 2
				t.buffer = ""
				t.pages = []interface{}{
				}
				t.state = 0
				t.fonts = []interface{}{
				}
				t.fontFiles = []interface{}{
				}
				t.diffs = []interface{}{
				}
				t.images = []interface{}{
				}
				t.links = []interface{}{
				}
				t.gradients = []interface{}{
				}
				t.inFooter = false
				t.lasth = 0
				t.fontFamily = ternary(defined("PDF_FONT_NAME_MAIN"),PDF_FONT_NAME_MAIN,"helvetica")
				t.fontStyle = ""
				t.fontSizePt = 12
				t.underline = false
				t.overline = false
				t.linethrough = false
				t.drawColor = "0 G"
				t.fillColor = "0 g"
				t.textColor = "0 g"
				t.colorFlag = false
				t.pdflayers = []interface{}{
				}
				// encryption values
				t.encrypted = false
				t.last_enc_key = ""
				// standard Unicode fonts
				t.coreFonts = map[string]string{
					"courier": "Courier",
					"courierB": "Courier-Bold",
					"courierI": "Courier-Oblique",
					"courierBI": "Courier-BoldOblique",
					"helvetica": "Helvetica",
					"helveticaB": "Helvetica-Bold",
					"helveticaI": "Helvetica-Oblique",
					"helveticaBI": "Helvetica-BoldOblique",
					"times": "Times-Roman",
					"timesB": "Times-Bold",
					"timesI": "Times-Italic",
					"timesBI": "Times-BoldItalic",
					"symbol": "Symbol",
					"zapfdingbats": "ZapfDingbats",
				}
				// set scale factor
				t.SetPageUnit(unit)
				// set page format and orientation
				t.setPageFormat(format, orientation)
				// page margins (1 cm)
				margin = 28.35 / t.k
				t.SetMargins(margin, margin)
				t.clMargin = t.lMargin
				t.crMargin = t.rMargin
				// internal cell padding
				cpadding = margin / 10
				t.SetCellPaddings(cpadding, 0, cpadding, 0)
				// cell margins
				t.SetCellMargins(0, 0, 0, 0)
				// line width (0.2 mm)
				t.lineWidth = 0.57 / t.k
				t.linestyleWidth = fmt.Sprintf("%f w", t.lineWidth * t.k)
				t.linestyleCap = "0 J"
				t.linestyleJoin = "0 j"
				t.linestyleDash = "[] 0 d"
				// automatic page break
				t.SetAutoPageBreak(true, 2 * margin)
				// full width display mode
				t.SetDisplayMode("fullwidth")
				// compression
				t.SetCompression()
				// set default PDF version number
				t.SetPDFVersion()
				t.tcpdflink = true
				t.encoding = encoding
				t.hREF = []interface{}{
				}
				t.getFontsList()
				t.fgcolor = map[string]float64{
					"R": 0,
					"G": 0,
					"B": 0,
				}
				t.strokecolor = map[string]float64{
					"R": 0,
					"G": 0,
					"B": 0,
				}
				t.bgcolor = map[string]float64{
					"R": 255,
					"G": 255,
					"B": 255,
				}
				t.extgstates = []interface{}{
				}
				t.SetTextShadow()
				// signature
				t.sign = false
				t.tsa_timestamp = false
				t.tsa_data = []interface{}{
				}
				t.signature_appearance = map[string]interface{}{
					"page": 1,
					"rect": "0 0 0 0",
					"name": "Signature",
				}
				t.empty_signature_appearance = []interface{}{
				}
				// user's rights
				t.ur["enabled"] = false
				t.ur["document"] = "/FullSave"
				t.ur["annots"] = "/Create/Delete/Modify/Copy/Import/Export"
				t.ur["form"] = "/Add/Delete/FillIn/Import/Export/SubmitStandalone/SpawnTemplate"
				t.ur["signature"] = "/Modify"
				t.ur["ef"] = "/Create/Delete/Modify/Import"
				t.ur["formex"] = ""
				// set default JPEG quality
				t.jpeg_quality = 75
				// initialize some settings
				utf8Bidi([]interface{}{
				}, "", false, t.isunicode, t.currentFont)
				// set default font
				t.SetFont(t.fontFamily, t.fontStyle, t.fontSizePt)
				t.SetHeaderFont([]interface{}{
					t.fontFamily,
					t.fontStyle,
					t.fontSizePt,
				})
				t.SetFooterFont([]interface{}{
					t.fontFamily,
					t.fontStyle,
					t.fontSizePt,
				})
	}

	// check if PCRE Unicode support is enabled

	if t.isunicode && PregMatch(&ParamsPregMatch{Pattern: `\pL`, Input: "a"}) == 1 {
				// PCRE unicode support is turned ON
				// \s     : any whitespace character
				// \p{Z}  : any separator
				// \p{Lo} : Unicode letter or ideograph that does not have lowercase and uppercase variants. Is used to chunk chinese words.
				// \xa0   : Unicode Character 'NO-BREAK SPACE' (U+00A0)
				// $this->setSpacesRE('/(?!\xa0)[\s\p{Z}\p{Lo}]/u');
				t.SetSpacesRE("/(?!\xa0)[\s\p{Z}]/u")
	} else {
				// PCRE unicode support is turned OFF
				t.SetSpacesRE("/[^\S\xa0]/")
	}

	t.default_form_prop = map[string]interface{}{
		"lineWidth": 1,
		"borderStyle": "solid",
		"fillColor": []float64{
			255,
			255,
			255,
		},
		"strokeColor": []float64{
			128,
			128,
			128,
		},
	}
	// set document creation and modification timestamp

	t.doc_creation_timestamp = time.Now().Unix()
	t.doc_modification_timestamp = t.doc_creation_timestamp
	// get default graphic vars

	t.default_graphic_vars = t.getGraphicVars()
	t.header_xobj_autoreset = false
	t.custom_xmp = ""
	t.custom_xmp_rdf = ""
}

func (t *TCPDF) __destruct() {
		// cleanup

	t._destroy(true)
}

func (t *TCPDF) SetPageUnit(unit string) {
		unit = strings.ToLower(unit)
	// Set scale factor

	switch unit {
	case "px":
	case "pt":
		{
		t.k = 1
		break
		}
	case "mm":
		{
		t.k = t.dpi / 25.4
		break
		}
	case "cm":
		{
		t.k = t.dpi / 2.54
		break
		}
	case "in":
		{
		t.k = t.dpi
		break
		}
	default:
	}

	t.pdfunit = unit
	if t.curOrientation != nil {
				t.SetPageOrientation(t.curOrientation)
	}

}

func (t *TCPDF) setPageFormat(format float64, orientation string) {
		var valid_effect []string
	var stansition_styles []string
	var pf []float64
	var valid_vals []string
	orientation = "P"
	if !Empty(format) && t.pagedim[t.page] != nil {
				// remove inherited values
				delete(t.pagedim, t.page)
	}

	if is_string(format) {
				// get page measures from format name
				pf = getPageSizeFromFormat(format)
				t.fwPt = pf[0]
				t.fhPt = pf[1]
	} else {
				// the boundaries of the physical medium on which the page shall be displayed or printed
				if format["MediaBox"] != nil {
								t.pagedim = setPageBoxes(t.page, "MediaBox", format["MediaBox"]["llx"], format["MediaBox"]["lly"], format["MediaBox"]["urx"], format["MediaBox"]["ury"], false, t.k, t.pagedim)
								t.fwPt = format["MediaBox"]["urx"] - format["MediaBox"]["llx"] * t.k
								t.fhPt = format["MediaBox"]["ury"] - format["MediaBox"]["lly"] * t.k
				} else {
								if format[0] != nil && is_numeric(format[0]) && format[1] != nil && is_numeric(format[1]) {
													pf = []float64{
														format[0] * t.k,
														format[1] * t.k,
													}
								} else {
													if !format["format"] != nil {
																			// default value
																			format["format"] = "A4"
													}
													pf = getPageSizeFromFormat(format["format"])
								}
								t.fwPt = pf[0]
								t.fhPt = pf[1]
								t.pagedim = setPageBoxes(t.page, "MediaBox", 0, 0, t.fwPt, t.fhPt, true, t.k, t.pagedim)
				}
				// the visible region of default user space
				if format["CropBox"] != nil {
								t.pagedim = setPageBoxes(t.page, "CropBox", format["CropBox"]["llx"], format["CropBox"]["lly"], format["CropBox"]["urx"], format["CropBox"]["ury"], false, t.k, t.pagedim)
				}
				// the region to which the contents of the page shall be clipped when output in a production environment
				if format["BleedBox"] != nil {
								t.pagedim = setPageBoxes(t.page, "BleedBox", format["BleedBox"]["llx"], format["BleedBox"]["lly"], format["BleedBox"]["urx"], format["BleedBox"]["ury"], false, t.k, t.pagedim)
				}
				// the intended dimensions of the finished page after trimming
				if format["TrimBox"] != nil {
								t.pagedim = setPageBoxes(t.page, "TrimBox", format["TrimBox"]["llx"], format["TrimBox"]["lly"], format["TrimBox"]["urx"], format["TrimBox"]["ury"], false, t.k, t.pagedim)
				}
				// the page's meaningful content (including potential white space)
				if format["ArtBox"] != nil {
								t.pagedim = setPageBoxes(t.page, "ArtBox", format["ArtBox"]["llx"], format["ArtBox"]["lly"], format["ArtBox"]["urx"], format["ArtBox"]["ury"], false, t.k, t.pagedim)
				}
				// specify the colours and other visual characteristics that should be used in displaying guidelines on the screen for the various page boundaries
				if format["BoxColorInfo"] != nil {
								t.pagedim[t.page]["BoxColorInfo"] = format["BoxColorInfo"]
				}
				if format["Rotate"] != nil && format["Rotate"] % 90 == 0 {
								// The number of degrees by which the page shall be rotated clockwise when displayed or printed. The value shall be a multiple of 90.
								t.pagedim[t.page]["Rotate"] = IntVal(format["Rotate"])
				}
				if format["PZ"] != nil {
								// The page's preferred zoom (magnification) factor
								t.pagedim[t.page]["PZ"] = FloatVal(format["PZ"])
				}
				if format["trans"] != nil {
								// The style and duration of the visual transition to use when moving from another page to the given page during a presentation
								if format["trans"]["Dur"] != nil {
													// The page's display duration
													t.pagedim[t.page]["trans"]["Dur"] = FloatVal(format["trans"]["Dur"])
								}
								stansition_styles = []string{
									"Split",
									"Blinds",
									"Box",
									"Wipe",
									"Dissolve",
									"Glitter",
									"R",
									"Fly",
									"Push",
									"Cover",
									"Uncover",
									"Fade",
								}
								if format["trans"]["S"] != nil && slices.Contains(stansition_styles, format["trans"]["S"]) {
													// The transition style that shall be used when moving to this page from another during a presentation
													t.pagedim[t.page]["trans"]["S"] = format["trans"]["S"]
													valid_effect = []string{
														"Split",
														"Blinds",
													}
													valid_vals = []string{
														"H",
														"V",
													}
													if format["trans"]["Dm"] != nil && slices.Contains(valid_effect, format["trans"]["S"]) && slices.Contains(valid_vals, format["trans"]["Dm"]) {
																			t.pagedim[t.page]["trans"]["Dm"] = format["trans"]["Dm"]
													}
													valid_effect = []string{
														"Split",
														"Box",
														"Fly",
													}
													valid_vals = []string{
														"I",
														"O",
													}
													if format["trans"]["M"] != nil && slices.Contains(valid_effect, format["trans"]["S"]) && slices.Contains(valid_vals, format["trans"]["M"]) {
																			t.pagedim[t.page]["trans"]["M"] = format["trans"]["M"]
													}
													valid_effect = []string{
														"Wipe",
														"Glitter",
														"Fly",
														"Cover",
														"Uncover",
														"Push",
													}
													if format["trans"]["Di"] != nil && slices.Contains(valid_effect, format["trans"]["S"]) {
																			if format["trans"]["Di"] == 90 || format["trans"]["Di"] == 180 && format["trans"]["S"] == "Wipe" || format["trans"]["Di"] == 315 && format["trans"]["S"] == "Glitter" || format["trans"]["Di"] == 0 || format["trans"]["Di"] == 270 {
																										t.pagedim[t.page]["trans"]["Di"] = IntVal(format["trans"]["Di"])
																			}
													}
													if format["trans"]["SS"] != nil && format["trans"]["S"] == "Fly" {
																			t.pagedim[t.page]["trans"]["SS"] = FloatVal(format["trans"]["SS"])
													}
													if format["trans"]["B"] != nil && format["trans"]["B"] == true && format["trans"]["S"] == "Fly" {
																			t.pagedim[t.page]["trans"]["B"] = "true"
													}
								} else {
													t.pagedim[t.page]["trans"]["S"] = "R"
								}
								if format["trans"]["D"] != nil {
													// The duration of the transition effect, in seconds
													t.pagedim[t.page]["trans"]["D"] = FloatVal(format["trans"]["D"])
								} else {
													t.pagedim[t.page]["trans"]["D"] = 1
								}
				}
	}

	t.SetPageOrientation(orientation)
}

func (t *TCPDF) SetPageOrientation(orientation string, autopagebreak bool, bottommargin float64) {
		var default_orientation string
	autopagebreak = null
	bottommargin = null
	if !t.pagedim[t.page]["MediaBox"] != nil {
				// the boundaries of the physical medium on which the page shall be displayed or printed
				t.pagedim = setPageBoxes(t.page, "MediaBox", 0, 0, t.fwPt, t.fhPt, true, t.k, t.pagedim)
	}

	if !t.pagedim[t.page]["CropBox"] != nil {
				// the visible region of default user space
				t.pagedim = setPageBoxes(t.page, "CropBox", t.pagedim[t.page]["MediaBox"]["llx"], t.pagedim[t.page]["MediaBox"]["lly"], t.pagedim[t.page]["MediaBox"]["urx"], t.pagedim[t.page]["MediaBox"]["ury"], true, t.k, t.pagedim)
	}

	if !t.pagedim[t.page]["BleedBox"] != nil {
				// the region to which the contents of the page shall be clipped when output in a production environment
				t.pagedim = setPageBoxes(t.page, "BleedBox", t.pagedim[t.page]["CropBox"]["llx"], t.pagedim[t.page]["CropBox"]["lly"], t.pagedim[t.page]["CropBox"]["urx"], t.pagedim[t.page]["CropBox"]["ury"], true, t.k, t.pagedim)
	}

	if !t.pagedim[t.page]["TrimBox"] != nil {
				// the intended dimensions of the finished page after trimming
				t.pagedim = setPageBoxes(t.page, "TrimBox", t.pagedim[t.page]["CropBox"]["llx"], t.pagedim[t.page]["CropBox"]["lly"], t.pagedim[t.page]["CropBox"]["urx"], t.pagedim[t.page]["CropBox"]["ury"], true, t.k, t.pagedim)
	}

	if !t.pagedim[t.page]["ArtBox"] != nil {
				// the page's meaningful content (including potential white space)
				t.pagedim = setPageBoxes(t.page, "ArtBox", t.pagedim[t.page]["CropBox"]["llx"], t.pagedim[t.page]["CropBox"]["lly"], t.pagedim[t.page]["CropBox"]["urx"], t.pagedim[t.page]["CropBox"]["ury"], true, t.k, t.pagedim)
	}

	if !t.pagedim[t.page]["Rotate"] != nil {
				// The number of degrees by which the page shall be rotated clockwise when displayed or printed. The value shall be a multiple of 90.
				t.pagedim[t.page]["Rotate"] = 0
	}

	if !t.pagedim[t.page]["PZ"] != nil {
				// The page's preferred zoom (magnification) factor
				t.pagedim[t.page]["PZ"] = 1
	}

	if t.fwPt > t.fhPt {
				// landscape
				default_orientation = "L"
	} else {
				// portrait
				default_orientation = "P"
	}

	valid_orientations := []string{
		"P",
		"L",
	}
	if Empty(orientation) {
				orientation = default_orientation
	} else {
				orientation = strings.ToUpper(orientation[0])
	}

	if slices.Contains(valid_orientations, orientation) && orientation != default_orientation {
				t.curOrientation = orientation
				t.wPt = t.fhPt
				t.hPt = t.fwPt
	} else {
				t.curOrientation = default_orientation
				t.wPt = t.fwPt
				t.hPt = t.fhPt
	}

	if abs(t.pagedim[t.page]["MediaBox"]["urx"] - t.hPt) < t.feps && abs(t.pagedim[t.page]["MediaBox"]["ury"] - t.wPt) < t.feps {
				// swap X and Y coordinates (change page orientation)
				t.pagedim = swapPageBoxCoordinates(t.page, t.pagedim)
	}

	t.w = t.wPt / t.k
	t.h = t.hPt / t.k
	if empty_string(autopagebreak) {
				if t.autoPageBreak != nil {
								autopagebreak = t.autoPageBreak
				} else {
								autopagebreak = true
				}
	}

	if empty_string(bottommargin) {
				if t.bMargin != nil {
								bottommargin = t.bMargin
				} else {
								// default value = 2 cm
								bottommargin = 2 * 28.35 / t.k
				}
	}

	t.SetAutoPageBreak(autopagebreak, bottommargin)
	// store page dimensions

	t.pagedim[t.page]["w"] = t.wPt
	t.pagedim[t.page]["h"] = t.hPt
	t.pagedim[t.page]["wk"] = t.w
	t.pagedim[t.page]["hk"] = t.h
	t.pagedim[t.page]["tm"] = t.tMargin
	t.pagedim[t.page]["bm"] = bottommargin
	t.pagedim[t.page]["lm"] = t.lMargin
	t.pagedim[t.page]["rm"] = t.rMargin
	t.pagedim[t.page]["pb"] = autopagebreak
	t.pagedim[t.page]["or"] = t.curOrientation
	t.pagedim[t.page]["olm"] = t.original_lMargin
	t.pagedim[t.page]["orm"] = t.original_rMargin
}

func (t *TCPDF) SetSpacesRE(re string) {
		re = "/[^\S\xa0]/"
	t.re_spaces = re
	re_parts := strings.Split("/", re)
	// get pattern parts

	t.re_space = []interface{}{
	}
	if re_parts[1] != nil && !Empty(re_parts[1]) {
				t.re_space["p"] = re_parts[1]
	} else {
				t.re_space["p"] = "[\s]"
	}

	// set pattern modifiers

	if re_parts[2] != nil && !Empty(re_parts[2]) {
				t.re_space["m"] = re_parts[2]
	} else {
				t.re_space["m"] = ""
	}

}

func (t *TCPDF) SetRTL(enable bool, resetx bool) {
		resetx = true
	enable = ternary(enable,true,false)
	resetx = resetx && enable != t.rtl
	t.rtl = enable
	t.tmprtl = false
	if resetx {
				t.Ln(0)
	}

}

func (t *TCPDF) GetRTL() bool {
		return t.rtl
}

func (t *TCPDF) SetTempRTL(mode interface{}) {
		newmode := false
	switch strings.ToUpper(mode) {
	case "LTR":
	case "L":
		{
		if t.rtl {
						newmode = "L"
		}

		break
		}
	case "RTL":
	case "R":
		{
		if !t.rtl {
						newmode = "R"
		}

		break
		}
	case false:
	default:
	}

	t.tmprtl = newmode
}

func (t *TCPDF) IsRTLTextDir() bool {
		return t.rtl || t.tmprtl == "R"
}

func (t *TCPDF) SetLastH(h float64) {
		t.lasth = h
}

func (t *TCPDF) GetCellHeight(fontsize float64, padding bool) float64 {
		padding = TRUE
	height := fontsize * t.cell_height_ratio
	if padding && !Empty(t.cell_padding) {
				height += t.cell_padding["T"] + t.cell_padding["B"]
	}

	return round(height, 6)
}

func (t *TCPDF) ResetLastH() {
		t.lasth = t.GetCellHeight(t.fontSize)
}

func (t *TCPDF) GetLastH() float64 {
		return t.lasth
}

func (t *TCPDF) SetImageScale(scale float64) {
		t.imgscale = scale
}

func (t *TCPDF) GetImageScale() float64 {
		return t.imgscale
}

func (t *TCPDF) GetPageDimensions(pagenum float64) interface{} {
		pagenum = null
	if Empty(pagenum) {
				pagenum = t.page
	}

	return t.pagedim[pagenum]
}

func (t *TCPDF) GetPageWidth(pagenum float64) float64 {
		pagenum = null
	if Empty(pagenum) {
				return t.w
	}

	return t.pagedim[pagenum]["w"]
}

func (t *TCPDF) GetPageHeight(pagenum float64) float64 {
		pagenum = null
	if Empty(pagenum) {
				return t.h
	}

	return t.pagedim[pagenum]["h"]
}

func (t *TCPDF) GetBreakMargin(pagenum float64) float64 {
		pagenum = null
	if Empty(pagenum) {
				return t.bMargin
	}

	return t.pagedim[pagenum]["bm"]
}

func (t *TCPDF) GetScaleFactor() float64 {
		return t.k
}

func (t *TCPDF) SetMargins(left float64, top float64, right float64, keepmargins bool) {
		right = null
	keepmargins = false
	// Set left, top and right margins

	t.lMargin = left
	t.tMargin = top
	if right == -1 || right == nil {
				right = left
	}

	t.rMargin = right
	if keepmargins {
				// overwrite original values
				t.original_lMargin = t.lMargin
				t.original_rMargin = t.rMargin
	}

}

func (t *TCPDF) SetLeftMargin(margin float64) {
		// Set left margin

	t.lMargin = margin
	if t.page > 0 && t.x < margin {
				t.x = margin
	}

}

func (t *TCPDF) SetTopMargin(margin float64) {
		// Set top margin

	t.tMargin = margin
	if t.page > 0 && t.y < margin {
				t.y = margin
	}

}

func (t *TCPDF) SetRightMargin(margin float64) {
		t.rMargin = margin
	if t.page > 0 && t.x > t.w - margin {
				t.x = t.w - margin
	}

}

func (t *TCPDF) SetCellPadding(pad float64) {
		if pad >= 0 {
				t.cell_padding["L"] = pad
				t.cell_padding["T"] = pad
				t.cell_padding["R"] = pad
				t.cell_padding["B"] = pad
	}

}

func (t *TCPDF) SetCellPaddings(left float64, top float64, right float64, bottom float64) {
		left = null
	top = null
	right = null
	bottom = null
	if !empty_string(left) && left >= 0 {
				t.cell_padding["L"] = left
	}

	if !empty_string(top) && top >= 0 {
				t.cell_padding["T"] = top
	}

	if !empty_string(right) && right >= 0 {
				t.cell_padding["R"] = right
	}

	if !empty_string(bottom) && bottom >= 0 {
				t.cell_padding["B"] = bottom
	}

}

func (t *TCPDF) GetCellPaddings() interface{} {
		return t.cell_padding
}

func (t *TCPDF) SetCellMargins(left float64, top float64, right float64, bottom float64) {
		left = null
	top = null
	right = null
	bottom = null
	if !empty_string(left) && left >= 0 {
				t.cell_margin["L"] = left
	}

	if !empty_string(top) && top >= 0 {
				t.cell_margin["T"] = top
	}

	if !empty_string(right) && right >= 0 {
				t.cell_margin["R"] = right
	}

	if !empty_string(bottom) && bottom >= 0 {
				t.cell_margin["B"] = bottom
	}

}

func (t *TCPDF) GetCellMargins() interface{} {
		return t.cell_margin
}

func (t *TCPDF) adjustCellPadding(brd interface{}) interface{} {
		var slen interface{}
	var adj float64
	var line_width float64
	var mode string
	var i float64
	var newbrd 
	brd = 0
	if Empty(brd) {
				return
	}

	if is_string(brd) {
				// convert string to array
				slen = len(brd)
				newbrd = []interface{}{
				}
				for i = 0;i < slen;i++ {
					newbrd[brd[i]] = true
				}
				brd = newbrd
	} else if brd == 1 || brd == true || is_numeric(brd) && float64(brd) > 0 {
				brd = map[string]bool{
					"LRTB": true,
				}
	}

	if !IsArray(brd) {
				return
	}

	// store current cell padding

	cp := t.cell_padding
	// select border mode

	if brd["mode"] != nil {
				mode = brd["mode"]
				delete(brd, "mode")
	} else {
				mode = "normal"
	}

	// process borders

	for border, style := range brd {
		line_width = t.lineWidth
		if IsArray(style) && style["width"] != nil {
						// get border width
						line_width = style["width"]
		}

		adj = 0
		// line width inside the cell

		switch mode {
		case "ext":
			{
			adj = 0
			break
			}
		case "int":
			{
			adj = line_width
			break
			}
		case "normal":
		default:
		}

		// correct internal cell padding if required to avoid overlap between text and lines

		if is_numeric(t.cell_padding["T"]) && t.cell_padding["T"] < adj && strings.Index(border, "T") != false {
						t.cell_padding["T"] = adj
		}

		if is_numeric(t.cell_padding["R"]) && t.cell_padding["R"] < adj && strings.Index(border, "R") != false {
						t.cell_padding["R"] = adj
		}

		if is_numeric(t.cell_padding["B"]) && t.cell_padding["B"] < adj && strings.Index(border, "B") != false {
						t.cell_padding["B"] = adj
		}

		if is_numeric(t.cell_padding["L"]) && t.cell_padding["L"] < adj && strings.Index(border, "L") != false {
						t.cell_padding["L"] = adj
		}

	}

	return map[string]float64{
		"T": t.cell_padding["T"] - cp["T"],
		"R": t.cell_padding["R"] - cp["R"],
		"B": t.cell_padding["B"] - cp["B"],
		"L": t.cell_padding["L"] - cp["L"],
	}
}

func (t *TCPDF) SetAutoPageBreak(auto bool, margin float64) {
		margin = 0
	t.autoPageBreak = ternary(auto,true,false)
	t.bMargin = margin
	t.pageBreakTrigger = t.h - margin
}

func (t *TCPDF) GetAutoPageBreak() bool {
		return t.autoPageBreak
}

func (t *TCPDF) SetDisplayMode(zoom interface{}, layout string, mode string) {
		layout = "SinglePage"
	mode = "UseNone"
	if zoom == "fullpage" || zoom == "fullwidth" || zoom == "real" || zoom == "default" || !is_string(zoom) {
				t.zoomMode = zoom
	} else {
				t.Error("Incorrect zoom display mode: " + zoom)
	}

	t.layoutMode = getPageLayoutMode(layout)
	t.pageMode = getPageMode(mode)
}

func (t *TCPDF) SetCompression(compress bool) {
		compress = true
	t.compress = false
	if function_exists("gzcompress") {
				if compress {
								if !t.pdfa_mode {
													t.compress = true
								}
				}
	}

}

func (t *TCPDF) SetSRGBmode(mode bool) {
		mode = false
	t.force_srgb = ternary(mode,true,false)
}

func (t *TCPDF) SetDocInfoUnicode(unicode bool) {
		unicode = true
	t.docinfounicode = ternary(unicode,true,false)
}

func (t *TCPDF) SetTitle(title string) {
		t.title = title
}

func (t *TCPDF) SetSubject(subject string) {
		t.subject = subject
}

func (t *TCPDF) SetAuthor(author string) {
		t.author = author
}

func (t *TCPDF) SetKeywords(keywords string) {
		t.keywords = keywords
}

func (t *TCPDF) SetCreator(creator string) {
		t.creator = creator
}

func (t *TCPDF) SetAllowLocalFiles(allowLocalFiles bool) {
		t.allowLocalFiles = bool(allowLocalFiles)
}

func (t *TCPDF) Error(msg string) {
		// unset all class variables

	t._destroy(true)
	if defined("K_TCPDF_THROW_EXCEPTION_ERROR") && !K_TCPDF_THROW_EXCEPTION_ERROR {
				die("<strong>TCPDF ERROR: </strong>" + msg)
	} else {
				new Exception("TCPDF ERROR: " + msg)
	}

}

func (t *TCPDF) Open() {
		t.state = 1
}

func (t *TCPDF) Close() {
		var font interface{}
	var gvars interface{}
	var lnk string
	var msg string
	if t.state == 3 {
				return
	}

	if t.page == 0 {
				t.AddPage()
	}

	t.EndLayer()
	if t.tcpdflink {
				// save current graphic settings
				gvars = t.getGraphicVars()
				t.SetEqualColumns()
				t.(true)
				t.SetAutoPageBreak(false)
				t.x = 0
				t.y = t.h - 1 / t.k
				t.lMargin = 0
				t._outSaveGraphicsState()
				font = ternary(defined("PDF_FONT_NAME_MAIN"),PDF_FONT_NAME_MAIN,"helvetica")
				t.SetFont(font, "", 1)
				t.SetTextRenderingMode(0, false, false)
				msg = "\x50\x6f\x77\x65\x72\x65\x64\x20\x62\x79\x20\x54\x43\x50\x44\x46\x20\x28\x77\x77\x77\x2e\x74\x63\x70\x64\x66\x2e\x6f\x72\x67\x29"
				lnk = "\x68\x74\x74\x70\x3a\x2f\x2f\x77\x77\x77\x2e\x74\x63\x70\x64\x66\x2e\x6f\x72\x67"
				t.Cell(0, 0, msg, 0, 0, "L", 0, lnk, 0, false, "D", "B")
				t._outRestoreGraphicsState()
				// restore graphic settings
				t.setGraphicVars(gvars)
	}

	// close page

	t.EndPage()
	// close document

	t._enddoc()
	// unset all class variables (except critical ones)

	t._destroy(false)
}

func (t *TCPDF) SetPage(pnum float64, resetmargins bool) {
		var deltam float64
	var oldpage float64
	resetmargins = false
	if pnum == t.page && t.state == 2 {
				return
	}

	if pnum > 0 && pnum <= t.numpages {
				t.state = 2
				// save current graphic settings
				// $gvars = $this->getGraphicVars();
				oldpage = t.page
				t.page = pnum
				t.wPt = t.pagedim[t.page]["w"]
				t.hPt = t.pagedim[t.page]["h"]
				t.w = t.pagedim[t.page]["wk"]
				t.h = t.pagedim[t.page]["hk"]
				t.tMargin = t.pagedim[t.page]["tm"]
				t.bMargin = t.pagedim[t.page]["bm"]
				t.original_lMargin = t.pagedim[t.page]["olm"]
				t.original_rMargin = t.pagedim[t.page]["orm"]
				t.autoPageBreak = t.pagedim[t.page]["pb"]
				t.curOrientation = t.pagedim[t.page]["or"]
				t.SetAutoPageBreak(t.autoPageBreak, t.bMargin)
				// restore graphic settings
				// $this->setGraphicVars($gvars);
				if resetmargins {
								t.lMargin = t.pagedim[t.page]["olm"]
								t.rMargin = t.pagedim[t.page]["orm"]
								t.SetY(t.tMargin)
				} else {
								// account for booklet mode
								if t.pagedim[t.page]["olm"] != t.pagedim[oldpage]["olm"] {
													deltam = t.pagedim[t.page]["olm"] - t.pagedim[t.page]["orm"]
													t.lMargin += deltam
													t.rMargin -= deltam
								}
				}
	} else {
				t.Error("Wrong page number on setPage() function: " + pnum)
	}

}

func (t *TCPDF) LastPage(resetmargins bool) {
		resetmargins = false
	t.SetPage(t.GetNumPages(), resetmargins)
}

func (t *TCPDF) GetPage() float64 {
		return t.page
}

func (t *TCPDF) GetNumPages() float64 {
		return t.numpages
}

func (t *TCPDF) AddTOCPage(orientation string, format interface{}, keepmargins bool) {
		orientation = ""
	format = ""
	keepmargins = false
	t.AddPage(orientation, format, keepmargins, true)
}

func (t *TCPDF) EndTOCPage() {
		t.EndPage(true)
}

func (t *TCPDF) AddPage(orientation string, format interface{}, keepmargins bool, tocpage bool) {
		orientation = ""
	format = ""
	keepmargins = false
	tocpage = false
	if t.inxobj {
				// we are inside an XObject template
				return
	}

	if !t.original_lMargin != nil || keepmargins {
				t.original_lMargin = t.lMargin
	}

	if !t.original_rMargin != nil || keepmargins {
				t.original_rMargin = t.rMargin
	}

	// terminate previous page

	t.EndPage()
	// start new page

	t.StartPage(orientation, format, tocpage)
}

func (t *TCPDF) EndPage(tocpage bool) {
		tocpage = false
	// check if page is already closed

	if t.page == 0 || t.numpages > t.page || !t.pageopen[t.page] {
				return
	}

	// print page footer

	t.setFooter()
	// close page

	t._endpage()
	// mark page as closed

	t.pageopen[t.page] = false
	if tocpage {
				t.tocpage = false
	}

}

func (t *TCPDF) StartPage(orientation string, format interface{}, tocpage bool) {
		var tmpoutlines 
	var tmplinks 
	var tmpdests 
	orientation = ""
	format = ""
	tocpage = false
	if tocpage {
				t.tocpage = true
	}

	// move page numbers of documents to be attached

	if t.tocpage {
				// move reference to unexistent pages (used for page attachments)
				// adjust outlines
				tmpoutlines = t.outlines
				for key, outline := range tmpoutlines {
					if !outline["f"] && outline["p"] > t.numpages {
										t.outlines[key]["p"] = outline["p"] + 1
					}
				}
				// adjust dests
				tmpdests = t.dests
				for key, dest := range tmpdests {
					if !dest["f"] && dest["p"] > t.numpages {
										t.dests[key]["p"] = dest["p"] + 1
					}
				}
				// adjust links
				tmplinks = t.links
				for key, link := range tmplinks {
					if !link["f"] && link["p"] > t.numpages {
										t.links[key]["p"] = link["p"] + 1
					}
				}
	}

	if t.numpages > t.page {
				// this page has been already added
				t.SetPage(t.page + 1)
				t.SetY(t.tMargin)
				return
	}

	// start a new page

	if t.state == 0 {
				t.Open()
	}

	t.numpages++
	t.swapMargins(t.booklet)
	// save current graphic settings

	gvars := t.getGraphicVars()
	// start new page

	t._beginpage(orientation, format)
	// mark page as open

	t.pageopen[t.page] = true
	// restore graphic settings

	t.setGraphicVars(gvars)
	// mark this point

	t.SetPageMark()
	// print page header

	t.setHeader()
	// restore graphic settings

	t.setGraphicVars(gvars)
	// mark this point

	t.SetPageMark()
	// print table header (if any)

	t.setTableHeader()
	// set mark for empty page check

	t.emptypagemrk[t.page] = t.pagelen[t.page]
}

func (t *TCPDF) SetPageMark() {
		t.intmrk[t.page] = t.pagelen[t.page]
	t.bordermrk[t.page] = t.intmrk[t.page]
	t.setContentMark()
}

func (t *TCPDF) setContentMark(page float64) {
		page = 0
	if page <= 0 {
				page = t.page
	}

	if t.footerlen[page] != nil {
				t.cntmrk[page] = t.pagelen[page] - t.footerlen[page]
	} else {
				t.cntmrk[page] = t.pagelen[page]
	}

}

func (t *TCPDF) SetHeaderData(ln string, lw float64, ht string, hs string, tc []float64, lc []float64) {
		ln = ""
	lw = 0
	ht = ""
	hs = ""
	tc = []float64{0,0,0}
	lc = []float64{0,0,0}
	t.header_logo = ln
	t.header_logo_width = lw
	t.header_title = ht
	t.header_string = hs
	t.header_text_color = tc
	t.header_line_color = lc
}

func (t *TCPDF) SetFooterData(tc []float64, lc []float64) {
		tc = []float64{0,0,0}
	lc = []float64{0,0,0}
	t.footer_text_color = tc
	t.footer_line_color = lc
}

func (t *TCPDF) GetHeaderData() map[string]interface{} {
		ret := []interface{}{
	}
	ret["logo"] = t.header_logo
	ret["logo_width"] = t.header_logo_width
	ret["title"] = t.header_title
	ret["string"] = t.header_string
	ret["text_color"] = t.header_text_color
	ret["line_color"] = t.header_line_color
	return ret
}

func (t *TCPDF) SetHeaderMargin(hm float64) {
		hm = 10
	t.header_margin = hm
}

func (t *TCPDF) GetHeaderMargin() float64 {
		return t.header_margin
}

func (t *TCPDF) SetFooterMargin(fm float64) {
		fm = 10
	t.footer_margin = fm
}

func (t *TCPDF) GetFooterMargin() float64 {
		return t.footer_margin
}

func (t *TCPDF) SetPrintHeader(val bool) {
		val = true
	t.print_header = ternary(val,true,false)
}

func (t *TCPDF) SetPrintFooter(val bool) {
		val = true
	t.print_footer = ternary(val,true,false)
}

func (t *TCPDF) GetImageRBX() float64 {
		return t.img_rb_x
}

func (t *TCPDF) GetImageRBY() float64 {
		return t.img_rb_y
}

func (t *TCPDF) ResetHeaderTemplate() {
		t.header_xobjid = false
}

func (t *TCPDF) SetHeaderTemplateAutoreset(val bool) {
		val = true
	t.header_xobj_autoreset = ternary(val,true,false)
}

func (t *TCPDF) Header() {
		var headerdata float64
	var headerfont interface{}
	var cw float64
	var header_x float64
	var cell_height interface{}
	var imgy float64
	var imgtype interface{}
	if t.header_xobjid == false {
				// start a new XObject Template
				t.header_xobjid = t.StartTemplate(t.w, t.tMargin)
				headerfont = t.GetHeaderFont()
				headerdata = t.GetHeaderData()
				t.y = t.header_margin
				if t.rtl {
								t.x = t.w - t.original_rMargin
				} else {
								t.x = t.original_lMargin
				}
				if headerdata["logo"] && headerdata["logo"] != K_BLANK_IMAGE {
								imgtype = getImageFileType(K_PATH_IMAGES + headerdata["logo"])
								if imgtype == "eps" || imgtype == "ai" {
													t.ImageEps(K_PATH_IMAGES + headerdata["logo"], "", "", headerdata["logo_width"])
								} else if imgtype == "svg" {
													t.ImageSVG(K_PATH_IMAGES + headerdata["logo"], "", "", headerdata["logo_width"])
								} else {
													t.Image(K_PATH_IMAGES + headerdata["logo"], "", "", headerdata["logo_width"])
								}
								imgy = t.GetImageRBY()
				} else {
								imgy = t.y
				}
				cell_height = t.GetCellHeight(headerfont[2] / t.k)
				// set starting margin for text data cell
				if t.GetRTL() {
								header_x = t.original_rMargin + headerdata["logo_width"] * 1.1
				} else {
								header_x = t.original_lMargin + headerdata["logo_width"] * 1.1
				}
				cw = t.w - t.original_lMargin - t.original_rMargin - headerdata["logo_width"] * 1.1
				t.SetTextColorArray(t.header_text_color)
				// header title
				t.SetFont(headerfont[0], "B", headerfont[2] + 1)
				t.SetX(header_x)
				t.Cell(cw, cell_height, headerdata["title"], 0, 1, "", 0, "", 0)
				// header string
				t.SetFont(headerfont[0], headerfont[1], headerfont[2])
				t.SetX(header_x)
				t.MultiCell(cw, cell_height, headerdata["string"], 0, "", 0, 1, "", "", true, 0, false, true, 0, "T", false)
				// print an ending header line
				t.SetLineStyle(map[string]interface{}{
					"width": 0.85 / t.k,
					"cap": "butt",
					"join": "miter",
					"dash": 0,
					"color": headerdata["line_color"],
				})
				t.SetY(2.835 / t.k + max(imgy, t.y))
				if t.rtl {
								t.SetX(t.original_rMargin)
				} else {
								t.SetX(t.original_lMargin)
				}
				t.Cell(t.w - t.original_lMargin - t.original_rMargin, 0, "", "T", 0, "C")
				t.EndTemplate()
	}

	// print header template

	x := 0
	dx := 0
	if !t.header_xobj_autoreset && t.booklet && t.page % 2 == 0 {
				// adjust margins for booklet mode
				dx = t.original_lMargin - t.original_rMargin
	}

	if t.rtl {
				x = t.w + dx
	} else {
				x = 0 + dx
	}

	t.PrintTemplate(t.header_xobjid, x, 0, 0, 0, "", "", false)
	if t.header_xobj_autoreset {
				// reset header xobject template at each page
				t.header_xobjid = false
	}

}

func (t *TCPDF) Footer() {
		var style map[string]interface{}
	var barcode_width interface{}
	var pagenumtxt string
	cur_y := t.y
	t.SetTextColorArray(t.footer_text_color)
	// set style for cell border

	line_width := 0.85 / t.k
	t.SetLineStyle(map[string]interface{}{
		"width": line_width,
		"cap": "butt",
		"join": "miter",
		"dash": 0,
		"color": t.footer_line_color,
	})
	// print document barcode

	barcode := t.GetBarcode()
	if !Empty(barcode) {
				t.Ln(line_width)
				barcode_width = round(t.w - t.original_lMargin - t.original_rMargin / 3)
				style = map[string]interface{}{
					"position": ternary(t.rtl,"R","L"),
					"align": ternary(t.rtl,"R","L"),
					"stretch": false,
					"fitwidth": true,
					"cellfitalign": "",
					"border": false,
					"padding": 0,
					"fgcolor": []float64{
						0,
						0,
						0,
					},
					"bgcolor": false,
					"text": false,
				}
				t.Write1DBarcode(barcode, "C128", "", cur_y + line_width, "", t.footer_margin / 3 - line_width, 0.3, style, "")
	}

	w_page := ternary(t.l["w_page"] != nil,t.l["w_page"] + " ","")
	if Empty(t.pagegroups) {
				pagenumtxt = w_page + t.GetAliasNumPage() + " / " + t.GetAliasNbPages()
	} else {
				pagenumtxt = w_page + t.GetPageNumGroupAlias() + " / " + t.GetPageGroupAlias()
	}

	t.SetY(cur_y)
	// Print page number

	if t.GetRTL() {
				t.SetX(t.original_rMargin)
				t.Cell(0, 0, pagenumtxt, "T", 0, "L")
	} else {
				t.SetX(t.original_lMargin)
				t.Cell(0, 0, t.GetAliasRightShift() + pagenumtxt, "T", 0, "R")
	}

}

func (t *TCPDF) setHeader() {
		if !t.print_header || t.state != 2 {
				return
	}

	t.inHeader = true
	t.setGraphicVars(t.default_graphic_vars)
	temp_thead := t.thead
	temp_theadMargins := t.theadMargins
	lasth := t.lasth
	newline := t.newline
	t._outSaveGraphicsState()
	t.rMargin = t.original_rMargin
	t.lMargin = t.original_lMargin
	t.SetCellPadding(0)
	// set current position

	if t.rtl {
				t.SetXY(t.original_rMargin, t.header_margin)
	} else {
				t.SetXY(t.original_lMargin, t.header_margin)
	}

	t.SetFont(t.header_font[0], t.header_font[1], t.header_font[2])
	t.Header()
	// restore position

	if t.rtl {
				t.SetXY(t.original_rMargin, t.tMargin)
	} else {
				t.SetXY(t.original_lMargin, t.tMargin)
	}

	t._outRestoreGraphicsState()
	t.lasth = lasth
	t.thead = temp_thead
	t.theadMargins = temp_theadMargins
	t.newline = newline
	t.inHeader = false
}

func (t *TCPDF) setFooter() {
		var temp_theadMargins 
	var temp_thead string
	var footer_y float64
	var lasth float64
	if t.state != 2 {
				return
	}

	t.inFooter = true
	// save current graphic settings

	gvars := t.getGraphicVars()
	// mark this point

	t.footerpos[t.page] = t.pagelen[t.page]
	t._out("\n")
	if t.print_footer {
				t.setGraphicVars(t.default_graphic_vars)
				t.current_column = 0
				t.num_columns = 1
				temp_thead = t.thead
				temp_theadMargins = t.theadMargins
				lasth = t.lasth
				t._outSaveGraphicsState()
				t.rMargin = t.original_rMargin
				t.lMargin = t.original_lMargin
				t.SetCellPadding(0)
				// set current position
				footer_y = t.h - t.footer_margin
				if t.rtl {
								t.SetXY(t.original_rMargin, footer_y)
				} else {
								t.SetXY(t.original_lMargin, footer_y)
				}
				t.SetFont(t.footer_font[0], t.footer_font[1], t.footer_font[2])
				t.Footer()
				// restore position
				if t.rtl {
								t.SetXY(t.original_rMargin, t.tMargin)
				} else {
								t.SetXY(t.original_lMargin, t.tMargin)
				}
				t._outRestoreGraphicsState()
				t.lasth = lasth
				t.thead = temp_thead
				t.theadMargins = temp_theadMargins
	}

	// restore graphic settings

	t.setGraphicVars(gvars)
	t.current_column = gvars["current_column"]
	t.num_columns = gvars["num_columns"]
	// calculate footer length

	t.footerlen[t.page] = t.pagelen[t.page] - t.footerpos[t.page] + 1
	t.inFooter = false
}

func (t *TCPDF) inPageBody() bool {
		return t.inHeader == false && t.inFooter == false
}

func (t *TCPDF) setTableHeader() {
		var prev_rMargin float64
	var prev_lMargin float64
	var gvars interface{}
	var prev_cell_padding map[string]float64
	if t.num_columns > 1 {
				// multi column mode
				return
	}

	if t.theadMargins["top"] != nil {
				// restore the original top-margin
				t.tMargin = t.theadMargins["top"]
				t.pagedim[t.page]["tm"] = t.tMargin
				t.y = t.tMargin
	}

	if !empty_string(t.thead) && !t.inthead {
				// set margins
				prev_lMargin = t.lMargin
				prev_rMargin = t.rMargin
				prev_cell_padding = t.cell_padding
				t.lMargin = t.theadMargins["lmargin"] + t.pagedim[t.page]["olm"] - t.pagedim[t.theadMargins["page"]]["olm"]
				t.rMargin = t.theadMargins["rmargin"] + t.pagedim[t.page]["orm"] - t.pagedim[t.theadMargins["page"]]["orm"]
				t.cell_padding = t.theadMargins["cell_padding"]
				if t.rtl {
								t.x = t.w - t.rMargin
				} else {
								t.x = t.lMargin
				}
				// account for special "cell" mode
				if t.theadMargins["cell"] {
								if t.rtl {
													t.x -= t.cell_padding["R"]
								} else {
													t.x += t.cell_padding["L"]
								}
				}
				gvars = t.getGraphicVars()
				if !Empty(t.theadMargins["gvars"]) {
								// set the correct graphic style
								t.setGraphicVars(t.theadMargins["gvars"])
								t.rMargin = gvars["rMargin"]
								t.lMargin = gvars["lMargin"]
				}
				// print table header
				t.WriteHTML(t.thead, false, false, false, false, "")
				t.setGraphicVars(gvars)
				// set new top margin to skip the table headers
				if !t.theadMargins["top"] != nil {
								t.theadMargins["top"] = t.tMargin
				}
				// store end of header position
				if !t.columns[0]["th"] != nil {
								t.columns[0]["th"] = []interface{}{
								}
				}
				t.columns[0]["th"]["\'" + t.page + "\'"] = t.y
				t.tMargin = t.y
				t.pagedim[t.page]["tm"] = t.tMargin
				t.lasth = 0
				t.lMargin = prev_lMargin
				t.rMargin = prev_rMargin
				t.cell_padding = prev_cell_padding
	}

}

func (t *TCPDF) PageNo() float64 {
		return t.page
}

func (t *TCPDF) GetAllSpotColors() interface{} {
		return t.spot_colors
}

func (t *TCPDF) AddSpotColor(name string, c float64, m float64, y float64, k float64) {
		var i float64
	if !t.spot_colors[name] != nil {
				i = 1 + len(t.spot_colors)
				t.spot_colors[name] = map[string]interface{}{
					"C": c,
					"M": m,
					"Y": y,
					"K": k,
					"name": name,
					"i": i,
				}
	}

}

func (t *TCPDF) SetSpotColor(_type interface{}, name string, tint float64) string {
		tint = 100
	spotcolor := getSpotColor(name, t.spot_colors)
	if spotcolor == false {
				t.Error("Undefined spot color: " + name + ", you must add it using the AddSpotColor() method.")
	}

	tint = max(0, min(100, tint)) / 100
	pdfcolor := fmt.Sprintf("/CS%d ", t.spot_colors[name]["i"])
	switch _type {
	case "draw":
		{
		pdfcolor += fmt.Sprintf("CS %f SCN", tint)
		t.drawColor = pdfcolor
		t.strokecolor = spotcolor
		break
		}
	case "fill":
		{
		pdfcolor += fmt.Sprintf("cs %f scn", tint)
		t.fillColor = pdfcolor
		t.bgcolor = spotcolor
		break
		}
	case "text":
		{
		pdfcolor += fmt.Sprintf("cs %f scn", tint)
		t.textColor = pdfcolor
		t.fgcolor = spotcolor
		break
		}
	}

	t.colorFlag = t.fillColor != t.textColor
	if t.state == 2 {
				t._out(pdfcolor)
	}

	if t.inxobj {
				// we are inside an XObject template
				t.xobjects[t.xobjid]["spot_colors"][name] = t.spot_colors[name]
	}

	return pdfcolor
}

func (t *TCPDF) SetDrawSpotColor(name string, tint float64) {
		tint = 100
	t.SetSpotColor("draw", name, tint)
}

func (t *TCPDF) SetFillSpotColor(name string, tint float64) {
		tint = 100
	t.SetSpotColor("fill", name, tint)
}

func (t *TCPDF) SetTextSpotColor(name string, tint float64) {
		tint = 100
	t.SetSpotColor("text", name, tint)
}

func (t *TCPDF) SetColorArray(_type interface{}, color interface{}, ret bool) string {
		var c interface{}
	var name interface{}
	var k interface{}
	var y interface{}
	var m interface{}
	ret = false
	if IsArray(color) {
				color = array_values(color)
				// component: grey, RGB red or CMYK cyan
				c = ternary(color[0] != nil,color[0],-1)
				// component: RGB green or CMYK magenta
				m = ternary(color[1] != nil,color[1],-1)
				// component: RGB blue or CMYK yellow
				y = ternary(color[2] != nil,color[2],-1)
				// component: CMYK black
				k = ternary(color[3] != nil,color[3],-1)
				// color name
				name = ternary(color[4] != nil,color[4],"")
				if c >= 0 {
								return t.SetColor(_type, c, m, y, k, ret, name)
				}
	}

	return ""
}

func (t *TCPDF) SetDrawColorArray(color interface{}, ret bool) string {
		ret = false
	return t.SetColorArray("draw", color, ret)
}

func (t *TCPDF) SetFillColorArray(color interface{}, ret bool) {
		ret = false
	return t.SetColorArray("fill", color, ret)
}

func (t *TCPDF) SetTextColorArray(color interface{}, ret bool) {
		ret = false
	return t.SetColorArray("text", color, ret)
}

func (t *TCPDF) SetColor(_type interface{}, col1 float64, col2 float64, col3 float64, col4 float64, ret bool, name string) string {
		var pdfcolor string
	var intcolor map[string]float64
	col1 = 0
	col2 = -1
	col3 = -1
	col4 = -1
	ret = false
	name = ""
	// set default values

	if !is_numeric(col1) {
				col1 = 0
	}

	if !is_numeric(col2) {
				col2 = -1
	}

	if !is_numeric(col3) {
				col3 = -1
	}

	if !is_numeric(col4) {
				col4 = -1
	}

	// set color by case

	suffix := ""
	if col2 == -1 && col3 == -1 && col4 == -1 {
				// Grey scale
				col1 = max(0, min(255, col1))
				intcolor = map[string]float64{
					"G": col1,
				}
				pdfcolor = fmt.Sprintf("%f ", col1 / 255)
				suffix = "g"
	} else if col4 == -1 {
				// RGB
				col1 = max(0, min(255, col1))
				col2 = max(0, min(255, col2))
				col3 = max(0, min(255, col3))
				intcolor = map[string]float64{
					"R": col1,
					"G": col2,
					"B": col3,
				}
				pdfcolor = fmt.Sprintf("%f %f %f ", col1 / 255, col2 / 255, col3 / 255)
				suffix = "rg"
	} else {
				col1 = max(0, min(100, col1))
				col2 = max(0, min(100, col2))
				col3 = max(0, min(100, col3))
				col4 = max(0, min(100, col4))
				if Empty(name) {
								// CMYK
								intcolor = map[string]float64{
									"C": col1,
									"M": col2,
									"Y": col3,
									"K": col4,
								}
								pdfcolor = fmt.Sprintf("%f %f %f %f ", col1 / 100, col2 / 100, col3 / 100, col4 / 100)
								suffix = "k"
				} else {
								// SPOT COLOR
								intcolor = map[string]interface{}{
									"C": col1,
									"M": col2,
									"Y": col3,
									"K": col4,
									"name": name,
								}
								t.AddSpotColor(name, col1, col2, col3, col4)
								pdfcolor = t.SetSpotColor(_type, name, 100)
				}
	}

	switch _type {
	case "draw":
		{
		pdfcolor += strings.ToUpper(suffix)
		t.drawColor = pdfcolor
		t.strokecolor = intcolor
		break
		}
	case "fill":
		{
		pdfcolor += suffix
		t.fillColor = pdfcolor
		t.bgcolor = intcolor
		break
		}
	case "text":
		{
		pdfcolor += suffix
		t.textColor = pdfcolor
		t.fgcolor = intcolor
		break
		}
	}

	t.colorFlag = t.fillColor != t.textColor
	if _type != "text" && t.state == 2 && _type != 0 {
				if !ret {
								t._out(pdfcolor)
				}
				return pdfcolor
	}

	return ""
}

func (t *TCPDF) SetDrawColor(col1 float64, col2 float64, col3 float64, col4 float64, ret bool, name string) string {
		col1 = 0
	col2 = -1
	col3 = -1
	col4 = -1
	ret = false
	name = ""
	return t.SetColor("draw", col1, col2, col3, col4, ret, name)
}

func (t *TCPDF) SetFillColor(col1 float64, col2 float64, col3 float64, col4 float64, ret bool, name string) string {
		col1 = 0
	col2 = -1
	col3 = -1
	col4 = -1
	ret = false
	name = ""
	return t.SetColor("fill", col1, col2, col3, col4, ret, name)
}

func (t *TCPDF) SetTextColor(col1 float64, col2 float64, col3 float64, col4 float64, ret bool, name string) string {
		col1 = 0
	col2 = -1
	col3 = -1
	col4 = -1
	ret = false
	name = ""
	return t.SetColor("text", col1, col2, col3, col4, ret, name)
}

func (t *TCPDF) GetStringWidth(s string, fontname string, fontstyle string, fontsize float64, getarray bool) interface{} {
		fontname = ""
	fontstyle = ""
	fontsize = 0
	getarray = false
	return t.GetArrStringWidth(utf8Bidi(UTF8StringToArray(s, t.isunicode, t.currentFont), s, t.tmprtl, t.isunicode, t.currentFont), fontname, fontstyle, fontsize, getarray)
}

func (t *TCPDF) GetArrStringWidth(sa interface{}, fontname string, fontstyle string, fontsize float64, getarray bool) interface{} {
		var prev_FontSizePt float64
	var prev_FontStyle string
	var prev_FontFamily interface{}
	var cw interface{}
	fontname = ""
	fontstyle = ""
	fontsize = 0
	getarray = false
	// store current values

	if !empty_string(fontname) {
				prev_FontFamily = t.fontFamily
				prev_FontStyle = t.fontStyle
				prev_FontSizePt = t.fontSizePt
				t.SetFont(fontname, fontstyle, fontsize, "", "default", false)
	}

	// convert UTF-8 array to Latin1 if required

	if t.isunicode && !t.IsUnicodeFont() {
				sa = UTF8ArrToLatin1Arr(sa)
	}

	w := 0
	// total width

	wa := []interface{}{
	}
	// array of characters widths

	for ck, char := range sa {
		// character width

		cw = t.GetCharWidth(char, sa[ck + 1] != nil)
		wa = append(wa, cw...)
		w += cw
	}

	// restore previous values

	if !empty_string(fontname) {
				t.SetFont(prev_FontFamily, prev_FontStyle, prev_FontSizePt, "", "default", false)
	}

	if getarray {
				return wa
	}

	return w
}

func (t *TCPDF) GetCharWidth(char float64, notlast bool) float64 {
		notlast = true
	// get raw width

	chw := t.GetRawCharWidth(char)
	if t.font_spacing < 0 || t.font_spacing > 0 && notlast {
				// increase/decrease font spacing
				chw += t.font_spacing
	}

	if t.font_stretching != 100 {
				// fixed stretching mode
				chw *= t.font_stretching / 100
	}

	return chw
}

func (t *TCPDF) GetRawCharWidth(char float64) float64 {
		var w float64
	if char == 173 {
				// SHY character will not be printed
				return 0
	}

	if t.currentFont["cw"][IntVal(char)] != nil {
				w = t.currentFont["cw"][IntVal(char)]
	} else if t.currentFont["dw"] != nil {
				// default width
				w = t.currentFont["dw"]
	} else if t.currentFont["cw"][32] != nil {
				// default width
				w = t.currentFont["cw"][32]
	} else {
				w = 600
	}

	return t.GetAbsFontMeasure(w)
}

func (t *TCPDF) GetNumChars(s string) float64 {
		if t.IsUnicodeFont() {
				return len(UTF8StringToArray(s, t.isunicode, t.currentFont))
	}

	return len(s)
}

func (t *TCPDF) getFontsList() {
		var file interface{}
	if fontsdir := opendir(_getfontpath()) != false {
				for file = readdir(fontsdir) != false {
					if Substr(&ParamsSubstr{s: file, start: -4}) == ".php" {
										t.fontlist = append(t.fontlist, strings.ToLower(basename(file, ".php")))
					}
				}
				closedir(fontsdir)
	}

}

func (t *TCPDF) AddFont(family string, style string, fontfile string, subset interface{}) interface{} {
		var i float64
	var nb interface{}
	var originalsize interface{}
	var file string
	var enc string
	var cw 
	var cidinfo map[string]interface{}
	var dw 
	var up float64
	var name string
	var _type string
	var tmp_fontfile string
	var size2 interface{}
	var diff interface{}
	var styles map[string]string
	var size1 interface{}
	var ctg string
	var cbbox 
	var ut float64
	var desc 
	var d float64
	style = ""
	fontfile = ""
	subset = "default"
	if subset == "default" {
				subset = t.font_subsetting
	}

	if t.pdfa_mode {
				subset = false
	}

	if empty_string(family) {
				if !empty_string(t.fontFamily) {
								family = t.fontFamily
				} else {
								t.Error("Empty font family")
				}
	}

	// move embedded styles on $style

	if Substr(&ParamsSubstr{s: family, start: -1}) == "I" {
				style += "I"
				family = Substr(&ParamsSubstr{s: family, start: 0, length: -1})
	}

	if Substr(&ParamsSubstr{s: family, start: -1}) == "B" {
				style += "B"
				family = Substr(&ParamsSubstr{s: family, start: 0, length: -1})
	}

	// normalize family name

	family = strings.ToLower(family)
	if !t.isunicode && family == "arial" {
				family = "helvetica"
	}

	if family == "symbol" || family == "zapfdingbats" {
				style = ""
	}

	if t.pdfa_mode && t.coreFonts[family] != nil {
				// all fonts must be embedded
				family = "pdfa" + family
	}

	tempstyle := strings.ToUpper(ternary(style == nil,"",style))
	style = ""
	// underline

	if strings.Index(tempstyle, "U") != false {
				t.underline = true
	} else {
				t.underline = false
	}

	// line-through (deleted)

	if strings.Index(tempstyle, "D") != false {
				t.linethrough = true
	} else {
				t.linethrough = false
	}

	// overline

	if strings.Index(tempstyle, "O") != false {
				t.overline = true
	} else {
				t.overline = false
	}

	// bold

	if strings.Index(tempstyle, "B") != false {
				style += "B"
	}

	// oblique

	if strings.Index(tempstyle, "I") != false {
				style += "I"
	}

	bistyle := style
	fontkey := family + style
	font_style := style + ternary(t.underline,"U","") + ternary(t.linethrough,"D","") + ternary(t.overline,"O","")
	fontdata := map[string]string{
		"fontkey": fontkey,
		"family": family,
		"style": font_style,
	}
	// check if the font has been already added

	fb := t.getFontBuffer(fontkey)
	if fb != false {
				if t.inxobj {
								// we are inside an XObject template
								t.xobjects[t.xobjid]["fonts"][fontkey] = fb["i"]
				}
				return fontdata
	}

	// get specified font directory (if any)

	fontdir := false
	if !empty_string(fontfile) {
				fontdir = dirname(fontfile)
				if empty_string(fontdir) || fontdir == "." {
								fontdir = ""
				} else {
								fontdir += "/"
				}
	}

	// true when the font style variation is missing

	missing_style := false
	// search and include font file

	if empty_string(fontfile) || !file_exists(fontfile) {
				// build a standard filenames for specified font
				tmp_fontfile = strings.ReplaceAll(family, " ", "") + strings.ToLower(style) + ".php"
				fontfile = getFontFullPath(tmp_fontfile, fontdir)
				if empty_string(fontfile) {
								missing_style = true
								// try to remove the style part
								tmp_fontfile = strings.ReplaceAll(family, " ", "") + ".php"
								fontfile = getFontFullPath(tmp_fontfile, fontdir)
				}
	}

	// include font file

	if !empty_string(fontfile) && file_exists(fontfile) {
				_type = nil
				name = nil
				desc = nil
				up = -nil
				ut = nil
				cw = nil
				cbbox = nil
				dw = nil
				enc = nil
				cidinfo = nil
				file = nil
				ctg = nil
				diff = nil
				originalsize = nil
				size1 = nil
				size2 = nil
				include(fontfile)
	} else {
				t.Error("Could not include font definition file: " + family + "")
	}

	// check font parameters

	if !_type != nil || !cw != nil {
				t.Error("The font definition file has a bad format: " + fontfile + "")
	}

	// SET default parameters

	if !file != nil || empty_string(file) {
				file = ""
	}

	if !enc != nil || empty_string(enc) {
				enc = ""
	}

	if !cidinfo != nil || empty_string(cidinfo) {
				cidinfo = map[string]interface{}{
					"Registry": "Adobe",
					"Ordering": "Identity",
					"Supplement": 0,
				}
				cidinfo["uni2cid"] = []interface{}{
				}
	}

	if !ctg != nil || empty_string(ctg) {
				ctg = ""
	}

	if !desc != nil || empty_string(desc) {
				desc = []interface{}{
				}
	}

	if !up != nil || empty_string(up) {
				up = -100
	}

	if !ut != nil || empty_string(ut) {
				ut = 50
	}

	if !cw != nil || empty_string(cw) {
				cw = []interface{}{
				}
	}

	if !dw != nil || empty_string(dw) {
				// set default width
				if desc["MissingWidth"] != nil && desc["MissingWidth"] > 0 {
								dw = desc["MissingWidth"]
				} else if cw[32] != nil {
								dw = cw[32]
				} else {
								dw = 600
				}
	}

	t.numfonts++
	if _type == "core" {
				name = t.coreFonts[fontkey]
				subset = false
	} else if _type == "TrueType" || _type == "Type1" {
				subset = false
	} else if _type == "TrueTypeUnicode" {
				enc = "Identity-H"
	} else if _type == "cidfont0" {
				if t.pdfa_mode {
								t.Error("All fonts must be embedded in PDF/A mode!")
				}
	} else {
				t.Error("Unknow font type: " + _type + "")
	}

	// set name if unset

	if Empty(name) {
				name = fontkey
	}

	// create artificial font style variations if missing (only works with non-embedded fonts)

	if _type != "core" && missing_style {
				// style variations
				styles = map[string]string{
					"": "",
					"B": ",Bold",
					"I": ",Italic",
					"BI": ",BoldItalic",
				}
				name += styles[bistyle]
				// artificial bold
				if strings.Index(bistyle, "B") != false {
								if desc["StemV"] != nil {
													// from normal to bold
													desc["StemV"] = round(desc["StemV"] * 1.75)
								} else {
													// bold
													desc["StemV"] = 123
								}
				}
				// artificial italic
				if strings.Index(bistyle, "I") != false {
								if desc["ItalicAngle"] != nil {
													desc["ItalicAngle"] -= 11
								} else {
													desc["ItalicAngle"] = -11
								}
								if desc["Flags"] != nil {
													desc["Flags"] |= 64
													// bit 7
								} else {
													desc["Flags"] = 64
								}
				}
	}

	// check if the array of characters bounding boxes is defined

	if !cbbox != nil {
				cbbox = []interface{}{
				}
	}

	// initialize subsetchars

	subsetchars := array_fill(0, 255, true)
	t.setFontBuffer(fontkey, map[string]interface{}{
		"fontkey": fontkey,
		"i": t.numfonts,
		"type": _type,
		"name": name,
		"desc": desc,
		"up": up,
		"ut": ut,
		"cw": cw,
		"cbbox": cbbox,
		"dw": dw,
		"enc": enc,
		"cidinfo": cidinfo,
		"file": file,
		"ctg": ctg,
		"subset": subset,
		"subsetchars": subsetchars,
	})
	if t.inxobj {
				// we are inside an XObject template
				t.xobjects[t.xobjid]["fonts"][fontkey] = t.numfonts
	}

	if !Empty(diff) {
				// Search existing encodings
				d = 0
				nb = len(t.diffs)
				for i = 1;i <= nb;i++ {
					if t.diffs[i] == diff {
										d = i
										break
					}
				}
				if d == 0 {
								d = nb + 1
								t.diffs[d] = diff
				}
				t.setFontSubBuffer(fontkey, "diff", d)
	}

	if !empty_string(file) {
				if !t.fontFiles[file] != nil {
								if strcasecmp(_type, "TrueType") == 0 || strcasecmp(_type, "TrueTypeUnicode") == 0 {
													t.fontFiles[file] = map[string]interface{}{
														"length1": originalsize,
														"fontdir": fontdir,
														"subset": subset,
														"fontkeys": []string{
															fontkey,
														},
													}
								} else if _type != "core" {
													t.fontFiles[file] = map[string]interface{}{
														"length1": size1,
														"length2": size2,
														"fontdir": fontdir,
														"subset": subset,
														"fontkeys": []string{
															fontkey,
														},
													}
								}
				} else {
								// update fontkeys that are sharing this font file
								t.fontFiles[file]["subset"] = t.fontFiles[file]["subset"] && subset
								if !slices.Contains(t.fontFiles[file]["fontkeys"], fontkey) {
													t.fontFiles[file]["fontkeys"] = append(t.fontFiles[file]["fontkeys"], fontkey...)
								}
				}
	}

	return fontdata
}

func (t *TCPDF) SetFont(family string, style string, size float64, fontfile string, subset interface{}, out bool) {
		style = ""
	size = null
	fontfile = ""
	subset = "default"
	out = true
	// Select a font; size given in points

	if size == nil {
				size = t.fontSizePt
	}

	if size < 0 {
				size = 0
	}

	// try to add font (if not already added)

	fontdata := t.AddFont(family, style, fontfile, subset)
	t.fontFamily = fontdata["family"]
	t.fontStyle = fontdata["style"]
	if t.currentFont["fontkey"] != nil && t.currentFont["subsetchars"] != nil {
				// save subset chars of the previous font
				t.setFontSubBuffer(t.currentFont["fontkey"], "subsetchars", t.currentFont["subsetchars"])
	}

	t.currentFont = t.getFontBuffer(fontdata["fontkey"])
	t.SetFontSize(size, out)
}

func (t *TCPDF) SetFontSize(size float64, out bool) {
		var font_ascent float64
	var font_height float64
	var bbox interface{}
	var font_descent float64
	out = true
	size = float64(size)
	// font size in points

	t.fontSizePt = size
	// font size in user units

	t.fontSize = size / t.k
	// calculate some font metrics

	if t.currentFont["desc"]["FontBBox"] != nil {
				bbox = strings.Split(" ", Substr(&ParamsSubstr{s: t.currentFont["desc"]["FontBBox"], start: 1, length: -1}))
				font_height = IntVal(bbox[3]) - IntVal(bbox[1]) * size / 1000
	} else {
				font_height = size * 1.219
	}

	if t.currentFont["desc"]["Ascent"] != nil && t.currentFont["desc"]["Ascent"] > 0 {
				font_ascent = t.currentFont["desc"]["Ascent"] * size / 1000
	}

	if t.currentFont["desc"]["Descent"] != nil && t.currentFont["desc"]["Descent"] <= 0 {
				font_descent = -t.currentFont["desc"]["Descent"] * size / 1000
	}

	if !font_ascent != nil && !font_descent != nil {
				// core font
				font_ascent = 0.76 * font_height
				font_descent = font_height - font_ascent
	} else if !font_descent != nil {
				font_descent = font_height - font_ascent
	} else if !font_ascent != nil {
				font_ascent = font_height - font_descent
	}

	t.fontAscent = font_ascent / t.k
	t.fontDescent = font_descent / t.k
	if out && t.page > 0 && t.currentFont["i"] != nil && t.state == 2 {
				t._out(fmt.Sprintf("BT /F%d %f Tf ET", t.currentFont["i"], t.fontSizePt))
	}

}

func (t *TCPDF) GetFontBBox() interface{} {
		var maxw float64
	var tmpbbox interface{}
	fbbox := []interface{}{
	}
	if t.currentFont["desc"]["FontBBox"] != nil {
				tmpbbox = strings.Split(" ", Substr(&ParamsSubstr{s: t.currentFont["desc"]["FontBBox"], start: 1, length: -1}))
				fbbox = array_map([]interface{}{
					this,
					"getAbsFontMeasure",
				}, tmpbbox)
	} else {
				// Find max width
				if t.currentFont["desc"]["MaxWidth"] != nil {
								maxw = t.GetAbsFontMeasure(IntVal(t.currentFont["desc"]["MaxWidth"]))
				} else {
								maxw = 0
								if t.currentFont["desc"]["MissingWidth"] != nil {
													maxw = max(maxw, t.currentFont["desc"]["MissingWidth"])
								}
								if t.currentFont["desc"]["AvgWidth"] != nil {
													maxw = max(maxw, t.currentFont["desc"]["AvgWidth"])
								}
								if t.currentFont["dw"] != nil {
													maxw = max(maxw, t.currentFont["dw"])
								}
								for char, w := range t.currentFont["cw"] {
									maxw = max(maxw, w)
								}
								if maxw == 0 {
													maxw = 600
								}
								maxw = t.GetAbsFontMeasure(maxw)
				}
				fbbox = []float64{
					0,
					0 - t.fontDescent,
					maxw,
					t.fontAscent,
				}
	}

	return fbbox
}

func (t *TCPDF) GetAbsFontMeasure(s float64) float64 {
		return s * t.fontSize / 1000
}

func (t *TCPDF) GetCharBBox(char float64) interface{} {
		var result []float64
	c := IntVal(char)
	if t.currentFont["cw"][c] != nil {
				// glyph is defined ... use zero width & height for glyphs without outlines
				result = []float64{
					0,
					0,
					0,
					0,
				}
				if t.currentFont["cbbox"][c] != nil {
								result = t.currentFont["cbbox"][c]
				}
				return array_map([]interface{}{
					this,
					"getAbsFontMeasure",
				}, result)
	}

	return false
}

func (t *TCPDF) GetFontDescent(font string, style string, size float64) float64 {
		var descent float64
	style = ""
	size = 0
	fontdata := t.AddFont(font, style)
	fontinfo := t.getFontBuffer(fontdata["fontkey"])
	if fontinfo["desc"]["Descent"] != nil && fontinfo["desc"]["Descent"] <= 0 {
				descent = -fontinfo["desc"]["Descent"] * size / 1000
	} else {
				descent = 1.219 * 0.24 * size
	}

	return descent / t.k
}

func (t *TCPDF) GetFontAscent(font string, style string, size float64) float64 {
		var ascent float64
	style = ""
	size = 0
	fontdata := t.AddFont(font, style)
	fontinfo := t.getFontBuffer(fontdata["fontkey"])
	if fontinfo["desc"]["Ascent"] != nil && fontinfo["desc"]["Ascent"] > 0 {
				ascent = fontinfo["desc"]["Ascent"] * size / 1000
	} else {
				ascent = 1.219 * 0.76 * size
	}

	return ascent / t.k
}

func (t *TCPDF) IsCharDefined(char interface{}, font string, style string) bool {
		font = ""
	style = ""
	if is_string(char) {
				// get character code
				char = UTF8StringToArray(char, t.isunicode, t.currentFont)
				char = char[0]
	}

	if empty_string(font) {
				if empty_string(style) {
								return t.currentFont["cw"][IntVal(char)] != nil
				}
				font = t.fontFamily
	}

	fontdata := t.AddFont(font, style)
	fontinfo := t.getFontBuffer(fontdata["fontkey"])
	return fontinfo["cw"][IntVal(char)] != nil
}

func (t *TCPDF) ReplaceMissingChars(text string, font string, style string, subs interface{}) string {
		font = ""
	style = ""
	subs = []any{}
	if Empty(subs) {
				return text
	}

	if empty_string(font) {
				font = t.fontFamily
	}

	fontdata := t.AddFont(font, style)
	fontinfo := t.getFontBuffer(fontdata["fontkey"])
	uniarr := UTF8StringToArray(text, t.isunicode, t.currentFont)
	for k, chr := range uniarr {
		if !fontinfo["cw"][chr] != nil {
						// this character is missing on the selected font
						if subs[chr] != nil {
											// we have available substitutions
											if IsArray(subs[chr]) {
																	for _, s := range subs[chr] {
																		if fontinfo["cw"][s] != nil {
																										uniarr[k] = s
																										break
																		}
																	}
											} else if fontinfo["cw"][subs[chr]] != nil {
																	uniarr[k] = subs[chr]
											}
						}
		}

	}

	return UniArrSubString(UTF8ArrayToUniArray(uniarr, t.isunicode))
}

func (t *TCPDF) SetDefaultMonospacedFont(font string) {
		t.default_monospaced_font = font
}

func (t *TCPDF) AddLink() {
		// create a new internal link

	n := len(t.links) + 1
	t.links[n] = map[string]interface{}{
		"p": 0,
		"y": 0,
		"f": false,
	}
	return n
}

func (t *TCPDF) SetLink(link float64, y float64, page interface{}) {
		y = 0
	page = -1
	fixed := false
	if !Empty(page) && Substr(&ParamsSubstr{s: page, start: 0, length: 1}) == "*" {
				page = IntVal(Substr(&ParamsSubstr{s: page, start: 1}))
				// this page number will not be changed when moving/add/deleting pages
				fixed = true
	}

	if page < 0 {
				page = t.page
	}

	if y == -1 {
				y = t.y
	}

	t.links[link] = map[string]interface{}{
		"p": page,
		"y": y,
		"f": fixed,
	}
}

func (t *TCPDF) Link(x float64, y float64, w float64, h float64, link interface{}, spaces float64) {
		spaces = 0
	t.Annotation(x, y, w, h, link, map[string]string{
		"Subtype": "Link",
	}, spaces)
}

func (t *TCPDF) Annotation(x float64, y float64, w float64, h float64, text string, opt interface{}, spaces float64) {
		var y1 
	var xt float64
	var j float64
	var y4 
	var x2 
	var x1 
	var ctm 
	var x3 
	var x4 
	var yt float64
	var i float64
	var y3 
	var y2 
	var maxid float64
	var page float64
	opt = map[string]string{"Subtype":"Text"}
	spaces = 0
	if t.inxobj {
				// store parameters for later use on template
				t.xobjects[t.xobjid]["annotations"] = append(t.xobjects[t.xobjid]["annotations"], map[string]interface{}{
					"x": x,
					"y": y,
					"w": w,
					"h": h,
					"text": text,
					"opt": opt,
					"spaces": spaces,
				}...)
				return
	}

	if x == "" {
				x = t.x
	}

	if y == "" {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	// recalculate coordinates to account for graphic transformations

	if t.transfmatrix != nil && !Empty(t.transfmatrix) {
				for i = t.transfmatrix_key;i > 0;i-- {
					maxid = len(t.transfmatrix[i]) - 1
					for j = maxid;j >= 0;j-- {
						ctm = t.transfmatrix[i][j]
						if ctm["a"] != nil {
												x = x * t.k
												y = t.h - y * t.k
												w = w * t.k
												h = h * t.k
												// top left
												xt = x
												yt = y
												x1 = ctm["a"] * xt + ctm["c"] * yt + ctm["e"]
												y1 = ctm["b"] * xt + ctm["d"] * yt + ctm["f"]
												// top right
												xt = x + w
												yt = y
												x2 = ctm["a"] * xt + ctm["c"] * yt + ctm["e"]
												y2 = ctm["b"] * xt + ctm["d"] * yt + ctm["f"]
												// bottom left
												xt = x
												yt = y - h
												x3 = ctm["a"] * xt + ctm["c"] * yt + ctm["e"]
												y3 = ctm["b"] * xt + ctm["d"] * yt + ctm["f"]
												// bottom right
												xt = x + w
												yt = y - h
												x4 = ctm["a"] * xt + ctm["c"] * yt + ctm["e"]
												y4 = ctm["b"] * xt + ctm["d"] * yt + ctm["f"]
												// new coordinates (rectangle area)
												x = min(x1, x2, x3, x4)
												y = max(y1, y2, y3, y4)
												w = max(x1, x2, x3, x4) - x / t.k
												h = y - min(y1, y2, y3, y4) / t.k
												x = x / t.k
												y = t.h - y / t.k
						}
					}
				}
	}

	if t.page <= 0 {
				page = 1
	} else {
				page = t.page
	}

	if !t.pageAnnots[page] != nil {
				t.pageAnnots[page] = []interface{}{
				}
	}

	t.pageAnnots[page] = append(t.pageAnnots[page], map[string]interface{}{
		"n": t.n++,
		"x": x,
		"y": y,
		"w": w,
		"h": h,
		"txt": text,
		"opt": opt,
		"numspaces": spaces,
	}...)
	if !t.pdfa_mode || t.pdfa_mode && t.pdfa_version == 3 {
				if opt["Subtype"] == "FileAttachment" || opt["Subtype"] == "Sound" && !empty_string(opt["FS"]) && file_exists(opt["FS"]) || isValidURL(opt["FS"]) && !t.embeddedfiles[basename(opt["FS"])] != nil {
								t.embeddedfiles[basename(opt["FS"])] = map[string]interface{}{
									"f": t.n++,
									"n": t.n++,
									"file": opt["FS"],
								}
				}
	}

	// Add widgets annotation's icons

	if opt["mk"]["i"] != nil && file_exists(opt["mk"]["i"]) {
				t.Image(opt["mk"]["i"], "", "", 10, 10, "", "", "", false, 300, "", false, false, 0, false, true)
	}

	if opt["mk"]["ri"] != nil && file_exists(opt["mk"]["ri"]) {
				t.Image(opt["mk"]["ri"], "", "", 0, 0, "", "", "", false, 300, "", false, false, 0, false, true)
	}

	if opt["mk"]["ix"] != nil && file_exists(opt["mk"]["ix"]) {
				t.Image(opt["mk"]["ix"], "", "", 0, 0, "", "", "", false, 300, "", false, false, 0, false, true)
	}

}

func (t *TCPDF) _putEmbeddedFiles() {
		var stream interface{}
	var filter string
	var out string
	var rawsize interface{}
	var data interface{}
	if t.pdfa_mode && t.pdfa_version != 3 {
				// embedded files are not allowed in PDF/A mode version 1 and 2
				return
	}

	reset(t.embeddedfiles)
	for filename, filedata := range t.embeddedfiles {
		data = t.getCachedFileContents(filedata["file"])
		if data != FALSE {
						rawsize = len(data)
						if rawsize > 0 {
											// update name tree
											t.efnames[filename] = filedata["f"] + " 0 R"
											// embedded file specification object
											out = t._getobj(filedata["f"]) + "\n"
											out += "<</Type /Filespec /F " + t._datastring(filename, filedata["f"])
											out += " /UF " + t._datastring(filename, filedata["f"])
											out += " /AFRelationship /Source"
											out += " /EF <</F " + filedata["n"] + " 0 R>> >>"
											out += "\n" + "endobj"
											t._out(out)
											// embedded file object
											filter = ""
											if t.compress {
																	data = gzcompress(data)
																	filter = " /Filter /FlateDecode"
											}
											if t.pdfa_version == 3 {
																	filter = " /Subtype /text#2Fxml"
											}
											stream = t._getrawstream(data, filedata["n"])
											out = t._getobj(filedata["n"]) + "\n"
											out += "<< /Type /EmbeddedFile" + filter + " /Length " + len(stream) + " /Params <</Size " + rawsize + ">> >>"
											out += " stream" + "\n" + stream + "\n" + "endstream"
											out += "\n" + "endobj"
											t._out(out)
						}
		}

	}

}

func (t *TCPDF) Text(x float64, y float64, txt string, fstroke float64, fclip bool, ffill bool, border interface{}, ln float64, align string, fill bool, link interface{}, stretch float64, ignore_min_height bool, calign string, valign string, rtloff bool) {
		fstroke = 0
	fclip = false
	ffill = true
	border = 0
	ln = 0
	align = ""
	fill = false
	link = ""
	stretch = 0
	ignore_min_height = false
	calign = "T"
	valign = "M"
	rtloff = false
	textrendermode := t.textrendermode
	textstrokewidth := t.textstrokewidth
	t.SetTextRenderingMode(fstroke, ffill, fclip)
	t.SetXY(x, y, rtloff)
	t.Cell(0, 0, txt, border, ln, align, fill, link, stretch, ignore_min_height, calign, valign)
	// restore previous rendering mode

	t.textrendermode = textrendermode
	t.textstrokewidth = textstrokewidth
}

func (t *TCPDF) AcceptPageBreak() bool {
		if t.num_columns > 1 {
				// multi column mode
				if t.current_column < t.num_columns - 1 {
								// go to next column
								t.SelectColumn(t.current_column + 1)
				} else if t.autoPageBreak {
								// add a new page
								t.AddPage()
								// set first column
								t.SelectColumn(0)
				}
				// avoid page breaking from checkPageBreak()
				return false
	}

	return t.autoPageBreak
}

func (t *TCPDF) checkPageBreak(h float64, y float64, addpage bool) bool {
		var oldpage float64
	var x float64
	h = 0
	y = null
	addpage = true
	if empty_string(y) {
				y = t.y
	}

	current_page := t.page
	if y + h > t.pageBreakTrigger && t.inPageBody() && t.AcceptPageBreak() {
				if addpage {
								// Automatic page break
								x = t.x
								t.AddPage(t.curOrientation)
								t.y = t.tMargin
								oldpage = t.page - 1
								if t.rtl {
													if t.pagedim[t.page]["orm"] != t.pagedim[oldpage]["orm"] {
																			t.x = x - t.pagedim[t.page]["orm"] - t.pagedim[oldpage]["orm"]
													} else {
																			t.x = x
													}
								} else {
													if t.pagedim[t.page]["olm"] != t.pagedim[oldpage]["olm"] {
																			t.x = x + t.pagedim[t.page]["olm"] - t.pagedim[oldpage]["olm"]
													} else {
																			t.x = x
													}
								}
				}
				return true
	}

	if current_page != t.page {
				// account for columns mode
				return true
	}

	return false
}

func (t *TCPDF) Cell(w float64, h float64, txt string, border interface{}, ln float64, align string, fill bool, link interface{}, stretch float64, ignore_min_height bool, calign string, valign string) {
		var min_cell_height interface{}
	var alpha map[string]interface{}
	var sc map[string]float64
	var fc map[string]float64
	var bc map[string]float64
	var y float64
	var x float64
	h = 0
	txt = ""
	border = 0
	ln = 0
	align = ""
	fill = false
	link = ""
	stretch = 0
	ignore_min_height = false
	calign = "T"
	valign = "M"
	prev_cell_margin := t.cell_margin
	prev_cell_padding := t.cell_padding
	t.adjustCellPadding(border)
	if !ignore_min_height {
				min_cell_height = t.GetCellHeight(t.fontSize)
				if h < min_cell_height {
								h = min_cell_height
				}
	}

	t.checkPageBreak(h + t.cell_margin["T"] + t.cell_margin["B"])
	// apply text shadow if enabled

	if t.txtshadow["enabled"] {
				// save data
				x = t.x
				y = t.y
				bc = t.bgcolor
				fc = t.fgcolor
				sc = t.strokecolor
				alpha = t.alpha
				// print shadow
				t.x += t.txtshadow["depth_w"]
				t.y += t.txtshadow["depth_h"]
				t.SetFillColorArray(t.txtshadow["color"])
				t.SetTextColorArray(t.txtshadow["color"])
				t.SetDrawColorArray(t.txtshadow["color"])
				if t.txtshadow["opacity"] != alpha["CA"] {
								t.SetAlpha(t.txtshadow["opacity"], t.txtshadow["blend_mode"])
				}
				if t.state == 2 {
								t._out(t.getCellCode(w, h, txt, border, ln, align, fill, link, stretch, true, calign, valign))
				}
				// restore data
				t.x = x
				t.y = y
				t.SetFillColorArray(bc)
				t.SetTextColorArray(fc)
				t.SetDrawColorArray(sc)
				if t.txtshadow["opacity"] != alpha["CA"] {
								t.SetAlpha(alpha["CA"], alpha["BM"], alpha["ca"], alpha["AIS"])
				}
	}

	if t.state == 2 {
				t._out(t.getCellCode(w, h, txt, border, ln, align, fill, link, stretch, true, calign, valign))
	}

	t.cell_padding = prev_cell_padding
	t.cell_margin = prev_cell_margin
}

func (t *TCPDF) getCellCode(w float64, h float64, txt string, border interface{}, ln float64, align string, fill bool, link interface{}, stretch float64, ignore_min_height bool, calign string, valign string) string {
		var xdk float64
	var txwidth float64
	var lowtail []interface{}
	var width float64
	var i float64
	var xk float64
	var op string
	var unicode_justification bool
	var upvowel []interface{}
	var longtail []interface{}
	var numchars interface{}
	var x float64
	var output 
	var dx float64
	var ch0 interface{}
	var tonemark []interface{}
	var unicode 
	var min_cell_height interface{}
	var spw float64
	var xdx float64
	var spacewidth float64
	var ch1 interface{}
	var lowvowel []interface{}
	var ty float64
	var xshift float64
	var ns interface{}
	var ratio float64
	var chn interface{}
	var ch2 interface{}
	var txt2 string
	var topchr interface{}
	h = 0
	txt = ""
	border = 0
	ln = 0
	align = ""
	fill = false
	link = ""
	stretch = 0
	ignore_min_height = false
	calign = "T"
	valign = "M"
	// replace 'NO-BREAK SPACE' (U+00A0) character with a simple space

	txt = ternary(is_null(txt),"",txt)
	txt = strings.ReplaceAll(txt, unichr(160, t.isunicode), " ")
	prev_cell_margin := t.cell_margin
	prev_cell_padding := t.cell_padding
	txt = removeSHY(txt, t.isunicode)
	rs := ""
	// string to be returned

	t.adjustCellPadding(border)
	if !ignore_min_height {
				min_cell_height = t.GetCellHeight(t.fontSize)
				if h < min_cell_height {
								h = min_cell_height
				}
	}

	k := t.k
	// check page for no-write regions and adapt page margins if necessary

	list(t.x, t.y) = t.checkPageRegions(h, t.x, t.y)
	if t.rtl {
				x = t.x - t.cell_margin["R"]
	} else {
				x = t.x + t.cell_margin["L"]
	}

	y := t.y + t.cell_margin["T"]
	prev_font_stretching := t.font_stretching
	prev_font_spacing := t.font_spacing
	// cell vertical alignment

	switch calign {
	case "A":
		{
		// font top

		switch valign {
		case "T":
			{
			// top

			y -= t.cell_padding["T"]
			break
			}
		case "B":
			{
			// bottom

			y -= h - t.cell_padding["B"] - t.fontAscent - t.fontDescent
			break
			}
		default:
		case "C":
		case "M":
			{
			// center

			y -= h - t.fontAscent - t.fontDescent / 2
			break
			}
		}

		break
		}
	case "L":
		{
		// font baseline

		switch valign {
		case "T":
			{
			// top

			y -= t.cell_padding["T"] + t.fontAscent
			break
			}
		case "B":
			{
			// bottom

			y -= h - t.cell_padding["B"] - t.fontDescent
			break
			}
		default:
		case "C":
		case "M":
			{
			// center

			y -= h + t.fontAscent - t.fontDescent / 2
			break
			}
		}

		break
		}
	case "D":
		{
		// font bottom

		switch valign {
		case "T":
			{
			// top

			y -= t.cell_padding["T"] + t.fontAscent + t.fontDescent
			break
			}
		case "B":
			{
			// bottom

			y -= h - t.cell_padding["B"]
			break
			}
		default:
		case "C":
		case "M":
			{
			// center

			y -= h + t.fontAscent + t.fontDescent / 2
			break
			}
		}

		break
		}
	case "B":
		{
		// cell bottom

		y -= h
		break
		}
	case "C":
	case "M":
		{
		// cell center

		y -= h / 2
		break
		}
	default:
	case "T":
		{
		// cell top

		break
		}
	}

	// text vertical alignment

	switch valign {
	case "T":
		{
		// top

		yt := y + t.cell_padding["T"]
		break
		}
	case "B":
		{
		// bottom

		yt = y + h - t.cell_padding["B"] - t.fontAscent - t.fontDescent
		break
		}
	default:
	case "C":
	case "M":
		{
		// center

		yt = y + h - t.fontAscent - t.fontDescent / 2
		break
		}
	}

	basefonty := yt + t.fontAscent
	if empty_string(w) || w <= 0 {
				if t.rtl {
								w = x - t.lMargin
				} else {
								w = t.w - t.rMargin - x
				}
	}

	s := ""
	// fill and borders

	if is_string(border) && len(border) == 4 {
				// full border
				border = 1
	}

	if fill || border == 1 {
				if fill {
								op = ternary(border == 1,"B","f")
				} else {
								op = "S"
				}
				if t.rtl {
								xk = x - w * k
				} else {
								xk = x * k
				}
				s += fmt.Sprintf("%f %f %f %f re %s ", xk, t.h - y * k, w * k, -h * k, op)
	}

	// draw borders

	s += t.getCellBorder(x, y, w, h, border)
	if txt != "" {
				txt2 = txt
				if t.isunicode {
								if t.currentFont["type"] == "core" || t.currentFont["type"] == "TrueType" || t.currentFont["type"] == "Type1" {
													txt2 = UTF8ToLatin1(txt2, t.isunicode, t.currentFont)
								} else {
													unicode = UTF8StringToArray(txt, t.isunicode, t.currentFont)
													// array of UTF-8 unicode values
													unicode = utf8Bidi(unicode, "", t.tmprtl, t.isunicode, t.currentFont)
													// replace thai chars (if any)
													if defined("K_THAI_TOPCHARS") && K_THAI_TOPCHARS == true {
																			// number of chars
																			numchars = len(unicode)
																			// po pla, for far, for fan
																			longtail = []interface{}{
																				0x0e1b,
																				0x0e1d,
																				0x0e1f,
																			}
																			// do chada, to patak
																			lowtail = []interface{}{
																				0x0e0e,
																				0x0e0f,
																			}
																			// mai hun arkad, sara i, sara ii, sara ue, sara uee
																			upvowel = []interface{}{
																				0x0e31,
																				0x0e34,
																				0x0e35,
																				0x0e36,
																				0x0e37,
																			}
																			// mai ek, mai tho, mai tri, mai chattawa, karan
																			tonemark = []interface{}{
																				0x0e48,
																				0x0e49,
																				0x0e4a,
																				0x0e4b,
																				0x0e4c,
																			}
																			// sara u, sara uu, pinthu
																			lowvowel = []interface{}{
																				0x0e38,
																				0x0e39,
																				0x0e3a,
																			}
																			output = []interface{}{
																			}
																			for i = 0;i < numchars;i++i {
																				if unicode[i] >= 0x0e00 && unicode[i] <= 0x0e5b {
																												ch0 = unicode[i]
																												ch1 = ternary(i > 0,unicode[i - 1],0)
																												ch2 = ternary(i > 1,unicode[i - 2],0)
																												chn = ternary(i < numchars - 1,unicode[i + 1],0)
																												if slices.Contains(tonemark, ch0) {
																																					if chn == 0x0e33 {
																																															// sara um
																																															if slices.Contains(longtail, ch1) {
																																																										// tonemark at upper left
																																																										output = append(output, t.replaceChar(ch0, 0xf713 + ch0 - 0x0e48)...)
																																															} else {
																																																										// tonemark at upper right (normal position)
																																																										output = append(output, ch0...)
																																															}
																																					} else if slices.Contains(longtail, ch1) || slices.Contains(longtail, ch2) && slices.Contains(lowvowel, ch1) {
																																															// tonemark at lower left
																																															output = append(output, t.replaceChar(ch0, 0xf705 + ch0 - 0x0e48)...)
																																					} else if slices.Contains(upvowel, ch1) {
																																															if slices.Contains(longtail, ch2) {
																																																										// tonemark at upper left
																																																										output = append(output, t.replaceChar(ch0, 0xf713 + ch0 - 0x0e48)...)
																																															} else {
																																																										// tonemark at upper right (normal position)
																																																										output = append(output, ch0...)
																																															}
																																					} else {
																																															// tonemark at lower right
																																															output = append(output, t.replaceChar(ch0, 0xf70a + ch0 - 0x0e48)...)
																																					}
																												} else if ch0 == 0x0e33 && slices.Contains(longtail, ch1) || slices.Contains(longtail, ch2) && slices.Contains(tonemark, ch1) {
																																					// add lower left nikhahit and sara aa
																																					if t.IsCharDefined(0xf711) && t.IsCharDefined(0x0e32) {
																																															output = append(output, 0xf711...)
																																															t.currentFont["subsetchars"][0xf711] = true
																																															output = append(output, 0x0e32...)
																																															t.currentFont["subsetchars"][0x0e32] = true
																																					} else {
																																															output = append(output, ch0...)
																																					}
																												} else if slices.Contains(longtail, ch1) {
																																					if ch0 == 0x0e31 {
																																															// lower left mai hun arkad
																																															output = append(output, t.replaceChar(ch0, 0xf710)...)
																																					} else if slices.Contains(upvowel, ch0) {
																																															// lower left
																																															output = append(output, t.replaceChar(ch0, 0xf701 + ch0 - 0x0e34)...)
																																					} else if ch0 == 0x0e47 {
																																															// lower left mai tai koo
																																															output = append(output, t.replaceChar(ch0, 0xf712)...)
																																					} else {
																																															// normal character
																																															output = append(output, ch0...)
																																					}
																												} else if slices.Contains(lowtail, ch1) && slices.Contains(lowvowel, ch0) {
																																					// lower vowel
																																					output = append(output, t.replaceChar(ch0, 0xf718 + ch0 - 0x0e38)...)
																												} else if ch0 == 0x0e0d && slices.Contains(lowvowel, chn) {
																																					// yo ying without lower part
																																					output = append(output, t.replaceChar(ch0, 0xf70f)...)
																												} else if ch0 == 0x0e10 && slices.Contains(lowvowel, chn) {
																																					// tho santan without lower part
																																					output = append(output, t.replaceChar(ch0, 0xf700)...)
																												} else {
																																					output = append(output, ch0...)
																												}
																				} else {
																												// non-thai character
																												output = append(output, unicode[i]...)
																				}
																			}
																			unicode = output
																			// update font subsetchars
																			t.setFontSubBuffer(t.currentFont["fontkey"], "subsetchars", t.currentFont["subsetchars"])
													}
													// end of K_THAI_TOPCHARS
													txt2 = arrUTF8ToUTF16BE(unicode, false)
								}
				}
				txt2 = _escape(txt2)
				// get current text width (considering general font stretching and spacing)
				txwidth = t.GetStringWidth(txt)
				width = txwidth
				// check for stretch mode
				if stretch > 0 {
								// calculate ratio between cell width and text width
								if width <= 0 {
													ratio = 1
								} else {
													ratio = w - t.cell_padding["L"] - t.cell_padding["R"] / width
								}
								// check if stretching is required
								if ratio < 1 || ratio > 1 && stretch % 2 == 0 {
													// the text will be stretched to fit cell width
													if stretch > 2 {
																			// set new character spacing
																			t.font_spacing += w - t.cell_padding["L"] - t.cell_padding["R"] - width / max(t.GetNumChars(txt) - 1, 1) * t.font_stretching / 100
													} else {
																			// set new horizontal stretching
																			t.font_stretching *= ratio
													}
													// recalculate text width (the text fills the entire cell)
													width = w - t.cell_padding["L"] - t.cell_padding["R"]
													// reset alignment
													align = ""
								}
				}
				if t.font_stretching != 100 {
								// apply font stretching
								rs += fmt.Sprintf("BT %f Tz ET ", t.font_stretching)
				}
				if t.font_spacing != 0 {
								// increase/decrease font spacing
								rs += fmt.Sprintf("BT %f Tc ET ", t.font_spacing * t.k)
				}
				if t.colorFlag && t.textrendermode < 4 {
								s += "q " + t.textColor + " "
				}
				// rendering mode
				s += fmt.Sprintf("BT %d Tr %f w ET ", t.textrendermode, t.textstrokewidth * t.k)
				// count number of spaces
				ns = substr_count(txt, Chr(32))
				// Justification
				spacewidth = 0
				if align == "J" && ns > 0 {
								if t.IsUnicodeFont() {
													// get string width without spaces
													width = t.GetStringWidth(strings.ReplaceAll(txt, " ", ""))
													// calculate average space width
													spacewidth = -1000 * w - width - t.cell_padding["L"] - t.cell_padding["R"] / ternary(ns,ns,1) / ternary(t.fontSize,t.fontSize,1)
													if t.font_stretching != 100 {
																			// word spacing is affected by stretching
																			spacewidth /= t.font_stretching / 100
													}
													// set word position to be used with TJ operator
													txt2 = strings.ReplaceAll(txt2, Chr(0) + Chr(32), ") " + fmt.Sprintf("%f", spacewidth) + " (")
													unicode_justification = true
								} else {
													// get string width
													width = txwidth
													// new space width
													spacewidth = w - width - t.cell_padding["L"] - t.cell_padding["R"] / ternary(ns,ns,1) * t.k
													if t.font_stretching != 100 {
																			// word spacing (Tw) is affected by stretching
																			spacewidth /= t.font_stretching / 100
													}
													// set word spacing
													rs += fmt.Sprintf("BT %f Tw ET ", spacewidth)
								}
								width = w - t.cell_padding["L"] - t.cell_padding["R"]
				}
				// replace carriage return characters
				txt2 = strings.ReplaceAll(txt2, "\r", " ")
				switch align {
				case "C":
					{
					dx = w - width / 2
					break
					}
				case "R":
					{
					if t.rtl {
										dx = t.cell_padding["R"]
					} else {
										dx = w - width - t.cell_padding["R"]
					}
					break
					}
				case "L":
					{
					if t.rtl {
										dx = w - width - t.cell_padding["L"]
					} else {
										dx = t.cell_padding["L"]
					}
					break
					}
				case "J":
				default:
				}
				if t.rtl {
								xdx = x - dx - width
				} else {
								xdx = x + dx
				}
				xdk = xdx * k
				// print text
				s += fmt.Sprintf("BT %f %f Td [(%s)] TJ ET", xdk, t.h - basefonty * k, txt2)
				if uniblock != nil {
								// @phpstan-ignore-line
								// print overlapping characters as separate string
								xshift = 0
								// horizontal shift
								ty = t.h - basefonty + 0.2 * t.fontSize * k
								spw = w - txwidth - t.cell_padding["L"] - t.cell_padding["R"] / ternary(ns,ns,1)
								for uk, uniarr := range uniblock {
									// @phpstan-ignore-line
									if uk % 2 == 0 {
															// x space to skip
															if spacewidth != 0 {
																						// justification shift
																						xshift += len(array_keys(uniarr, 32)) * spw
															}
															xshift += t.GetArrStringWidth(uniarr)
															// + shift justification
									} else {
															// character to print
															topchr = arrUTF8ToUTF16BE(uniarr, false)
															topchr = _escape(topchr)
															s += fmt.Sprintf(" BT %f %f Td [(%s)] TJ ET", xdk + xshift * k, ty, topchr)
									}
								}
				}
				if t.underline {
								s += " " + t._dounderlinew(xdx, basefonty, width)
				}
				if t.linethrough {
								s += " " + t._dolinethroughw(xdx, basefonty, width)
				}
				if t.overline {
								s += " " + t._dooverlinew(xdx, basefonty, width)
				}
				if t.colorFlag && t.textrendermode < 4 {
								s += " Q"
				}
				if link {
								t.Link(xdx, yt, width, t.fontAscent + t.fontDescent, link, ns)
				}
	}

	// output cell

	if s {
				// output cell
				rs += s
				if t.font_spacing != 0 {
								// reset font spacing mode
								rs += " BT 0 Tc ET"
				}
				if t.font_stretching != 100 {
								// reset font stretching mode
								rs += " BT 100 Tz ET"
				}
	}

	// reset word spacing

	if !t.IsUnicodeFont() && align == "J" {
				rs += " BT 0 Tw ET"
	}

	// reset stretching and spacing

	t.font_stretching = prev_font_stretching
	t.font_spacing = prev_font_spacing
	t.lasth = h
	if ln > 0 {
				// Go to the beginning of the next line
				t.y = y + h + t.cell_margin["B"]
				if ln == 1 {
								if t.rtl {
													t.x = t.w - t.rMargin
								} else {
													t.x = t.lMargin
								}
				}
	} else {
				// go left or right by case
				if t.rtl {
								t.x = x - w - t.cell_margin["L"]
				} else {
								t.x = x + w + t.cell_margin["R"]
				}
	}

	gstyles := "" + t.linestyleWidth + " " + t.linestyleCap + " " + t.linestyleJoin + " " + t.linestyleDash + " " + t.drawColor + " " + t.fillColor + "\n"
	rs = gstyles + rs
	t.cell_padding = prev_cell_padding
	t.cell_margin = prev_cell_margin
	return rs
}

func (t *TCPDF) replaceChar(oldchar float64, newchar float64) float64 {
		if t.IsCharDefined(newchar) {
				// add the new char on the subset list
				t.currentFont["subsetchars"][newchar] = true
				// return the new character
				return newchar
	}

	// return the old char

	return oldchar
}

func (t *TCPDF) getCellBorder(x float64, y float64, w float64, h float64, brd interface{}) string {
		var yB float64
	var yT float64
	var xL float64
	var prev_style string
	var i float64
	var off float64
	var mode string
	var newbrd 
	var slen interface{}
	var yR float64
	var xB float64
	var xT float64
	var yL float64
	var xR float64
	var xeR float64
	var xeL float64
	s := ""
	// string to be returned

	if Empty(brd) {
				return s
	}

	if brd == 1 {
				brd = map[string]bool{
					"LRTB": true,
				}
	}

	// calculate coordinates for border

	k := t.k
	if t.rtl {
				xeL = x - w * k
				xeR = x * k
	} else {
				xeL = x * k
				xeR = x + w * k
	}

	yeL := t.h - y + h * k
	yeT := t.h - y * k
	xeT := xeL
	xeB := xeR
	yeR := yeT
	yeB := yeL
	if is_string(brd) {
				// convert string to array
				slen = len(brd)
				newbrd = []interface{}{
				}
				for i = 0;i < slen;i++ {
					newbrd[brd[i]] = map[string]string{
						"cap": "square",
						"join": "miter",
					}
				}
				brd = newbrd
	}

	if brd["mode"] != nil {
				mode = brd["mode"]
				delete(brd, "mode")
	} else {
				mode = "normal"
	}

	for border, style := range brd {
		if IsArray(style) && !Empty(style) {
						// apply border style
						prev_style = t.linestyleWidth + " " + t.linestyleCap + " " + t.linestyleJoin + " " + t.linestyleDash + " " + t.drawColor + " "
						s += t.SetLineStyle(style, true) + "\n"
		}

		switch mode {
		case "ext":
			{
			off = t.lineWidth / 2 * k
			xL = xeL - off
			xR = xeR + off
			yT = yeT + off
			yL = yeL - off
			xT = xL
			xB = xR
			yR = yT
			yB = yL
			w += t.lineWidth
			h += t.lineWidth
			break
			}
		case "int":
			{
			off = t.lineWidth / 2 * k
			xL = xeL + off
			xR = xeR - off
			yT = yeT - off
			yL = yeL + off
			xT = xL
			xB = xR
			yR = yT
			yB = yL
			w -= t.lineWidth
			h -= t.lineWidth
			break
			}
		case "normal":
		default:
		}

		// draw borders by case

		if len(border) == 4 {
						s += fmt.Sprintf("%f %f %f %f re S ", xT, yT, w * k, -h * k)
		} else if len(border) == 3 {
						if strings.Index(border, "B") == false {
											// LTR
											s += fmt.Sprintf("%f %f m ", xL, yL)
											s += fmt.Sprintf("%f %f l ", xT, yT)
											s += fmt.Sprintf("%f %f l ", xR, yR)
											s += fmt.Sprintf("%f %f l ", xB, yB)
											s += "S "
						} else if strings.Index(border, "L") == false {
											// TRB
											s += fmt.Sprintf("%f %f m ", xT, yT)
											s += fmt.Sprintf("%f %f l ", xR, yR)
											s += fmt.Sprintf("%f %f l ", xB, yB)
											s += fmt.Sprintf("%f %f l ", xL, yL)
											s += "S "
						} else if strings.Index(border, "T") == false {
											// RBL
											s += fmt.Sprintf("%f %f m ", xR, yR)
											s += fmt.Sprintf("%f %f l ", xB, yB)
											s += fmt.Sprintf("%f %f l ", xL, yL)
											s += fmt.Sprintf("%f %f l ", xT, yT)
											s += "S "
						} else if strings.Index(border, "R") == false {
											// BLT
											s += fmt.Sprintf("%f %f m ", xB, yB)
											s += fmt.Sprintf("%f %f l ", xL, yL)
											s += fmt.Sprintf("%f %f l ", xT, yT)
											s += fmt.Sprintf("%f %f l ", xR, yR)
											s += "S "
						}
		} else if len(border) == 2 {
						if strings.Index(border, "L") != false && strings.Index(border, "T") != false {
											// LT
											s += fmt.Sprintf("%f %f m ", xL, yL)
											s += fmt.Sprintf("%f %f l ", xT, yT)
											s += fmt.Sprintf("%f %f l ", xR, yR)
											s += "S "
						} else if strings.Index(border, "T") != false && strings.Index(border, "R") != false {
											// TR
											s += fmt.Sprintf("%f %f m ", xT, yT)
											s += fmt.Sprintf("%f %f l ", xR, yR)
											s += fmt.Sprintf("%f %f l ", xB, yB)
											s += "S "
						} else if strings.Index(border, "R") != false && strings.Index(border, "B") != false {
											// RB
											s += fmt.Sprintf("%f %f m ", xR, yR)
											s += fmt.Sprintf("%f %f l ", xB, yB)
											s += fmt.Sprintf("%f %f l ", xL, yL)
											s += "S "
						} else if strings.Index(border, "B") != false && strings.Index(border, "L") != false {
											// BL
											s += fmt.Sprintf("%f %f m ", xB, yB)
											s += fmt.Sprintf("%f %f l ", xL, yL)
											s += fmt.Sprintf("%f %f l ", xT, yT)
											s += "S "
						} else if strings.Index(border, "L") != false && strings.Index(border, "R") != false {
											// LR
											s += fmt.Sprintf("%f %f m ", xL, yL)
											s += fmt.Sprintf("%f %f l ", xT, yT)
											s += "S "
											s += fmt.Sprintf("%f %f m ", xR, yR)
											s += fmt.Sprintf("%f %f l ", xB, yB)
											s += "S "
						} else if strings.Index(border, "T") != false && strings.Index(border, "B") != false {
											// TB
											s += fmt.Sprintf("%f %f m ", xT, yT)
											s += fmt.Sprintf("%f %f l ", xR, yR)
											s += "S "
											s += fmt.Sprintf("%f %f m ", xB, yB)
											s += fmt.Sprintf("%f %f l ", xL, yL)
											s += "S "
						}
		} else {
						// strlen($border) == 1
						if strings.Index(border, "L") != false {
											// L
											s += fmt.Sprintf("%f %f m ", xL, yL)
											s += fmt.Sprintf("%f %f l ", xT, yT)
											s += "S "
						} else if strings.Index(border, "T") != false {
											// T
											s += fmt.Sprintf("%f %f m ", xT, yT)
											s += fmt.Sprintf("%f %f l ", xR, yR)
											s += "S "
						} else if strings.Index(border, "R") != false {
											// R
											s += fmt.Sprintf("%f %f m ", xR, yR)
											s += fmt.Sprintf("%f %f l ", xB, yB)
											s += "S "
						} else if strings.Index(border, "B") != false {
											// B
											s += fmt.Sprintf("%f %f m ", xB, yB)
											s += fmt.Sprintf("%f %f l ", xL, yL)
											s += "S "
						}
		}

		if IsArray(style) && !Empty(style) {
						// reset border style to previous value
						s += "\n" + t.linestyleWidth + " " + t.linestyleCap + " " + t.linestyleJoin + " " + t.linestyleDash + " " + t.drawColor + "\n"
		}

	}

	return s
}

func (t *TCPDF) MultiCell(w float64, h float64, txt string, border interface{}, align string, fill bool, ln float64, x float64, y float64, reseth bool, stretch float64, ishtml bool, autopadding bool, maxh float64, valign string, fitcell bool) float64 {
		var pend string
	var cborder interface{}
	var tmpresth float64
	var diff float64
	var fmax float64
	var fmin float64
	var dr float64
	var skip float64
	var fmid float64
	var diff_epsilon float64
	var prev_FontSizePt float64
	var nl float64
	var ox float64
	var pagemarkkey interface{}
	var ccode string
	var dl float64
	var newh float64
	var pagemark float64
	var offsetlen interface{}
	var column float64
	var maxit float64
	var text_height float64
	var tobottom float64
	var pstart string
	var pagebuff float64
	border = 0
	align = "J"
	fill = false
	ln = 1
	x = null
	y = null
	reseth = true
	stretch = 0
	ishtml = false
	autopadding = true
	maxh = 0
	valign = "T"
	fitcell = false
	prev_cell_margin := t.cell_margin
	prev_cell_padding := t.cell_padding
	// adjust internal padding

	t.adjustCellPadding(border)
	mc_padding := t.cell_padding
	mc_margin := t.cell_margin
	t.cell_padding["T"] = 0
	t.cell_padding["B"] = 0
	t.SetCellMargins(0, 0, 0, 0)
	if empty_string(t.lasth) || reseth {
				// reset row height
				t.ResetLastH()
	}

	if !empty_string(y) {
				t.SetY(y)
				// set y in order to convert negative y values to positive ones
	}

	y = t.GetY()
	resth := 0
	if h > 0 && t.inPageBody() && y + h + mc_margin["T"] + mc_margin["B"] > t.pageBreakTrigger {
				// spit cell in more pages/columns
				newh = t.pageBreakTrigger - y
				resth = h - newh
				// cell to be printed on the next page/column
				h = newh
	}

	// get current page number

	startpage := t.page
	// get current column

	startcolumn := t.current_column
	if !empty_string(x) {
				t.SetX(x)
	} else {
				x = t.GetX()
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(0, x, y)
	// apply margins

	oy := y + mc_margin["T"]
	if t.rtl {
				ox = t.w - x - mc_margin["R"]
	} else {
				ox = x + mc_margin["L"]
	}

	t.x = ox
	t.y = oy
	// set width

	if empty_string(w) || w <= 0 {
				if t.rtl {
								w = t.x - t.lMargin - mc_margin["L"]
				} else {
								w = t.w - t.x - t.rMargin - mc_margin["R"]
				}
	}

	// store original margin values

	lMargin := t.lMargin
	rMargin := t.rMargin
	if t.rtl {
				t.rMargin = t.w - t.x
				t.lMargin = t.x - w
	} else {
				t.lMargin = t.x
				t.rMargin = t.w - t.x - w
	}

	t.clMargin = t.lMargin
	t.crMargin = t.rMargin
	if autopadding {
				// add top padding
				t.y += mc_padding["T"]
	}

	if ishtml {
				// ******* Write HTML text
				t.WriteHTML(txt, true, false, reseth, true, align)
				nl = 1
	} else {
				// ******* Write simple text
				prev_FontSizePt = t.fontSizePt
				if fitcell {
								// ajust height values
								tobottom = t.h - t.y - t.bMargin - t.cell_padding["T"] - t.cell_padding["B"]
								h = maxh = max(min(h, tobottom), min(maxh, tobottom))
				}
				// vertical alignment
				if maxh > 0 {
								// get text height
								text_height = t.GetStringHeight(w, txt, reseth, autopadding, mc_padding, border)
								if fitcell && text_height > maxh && t.fontSizePt > 1 {
													// try to reduce font size to fit text on cell (use a quick search algorithm)
													fmin = 1
													fmax = t.fontSizePt
													diff_epsilon = 1 / t.k
													// one point (min resolution)
													maxit = 2 * min(100, max(10, IntVal(fmax)))
													// max number of iterations
													for maxit >= 0 {
														fmid = fmax + fmin / 2
														t.SetFontSize(fmid, false)
														t.ResetLastH()
														text_height = t.GetStringHeight(w, txt, reseth, autopadding, mc_padding, border)
														diff = maxh - text_height
														if diff >= 0 {
																					if diff <= diff_epsilon {
																													break
																					}
																					fmin = fmid
														} else {
																					fmax = fmid
														}
														maxit--
													}
													if maxit < 0 {
																			// premature exit, we get the minimum font value to fit the cell
																			t.SetFontSize(fmin)
																			t.ResetLastH()
																			text_height = t.GetStringHeight(w, txt, reseth, autopadding, mc_padding, border)
													} else {
																			t.SetFontSize(fmid)
																			t.ResetLastH()
													}
								}
								if text_height < maxh {
													if valign == "M" {
																			// text vertically centered
																			t.y += maxh - text_height / 2
													} else if valign == "B" {
																			// text vertically aligned on bottom
																			t.y += maxh - text_height
													}
								}
				}
				nl = t.Write(t.lasth, txt, "", 0, align, true, stretch, false, true, maxh, 0, mc_margin)
				if fitcell {
								// restore font size
								t.SetFontSize(prev_FontSizePt)
				}
	}

	if autopadding {
				// add bottom padding
				t.y += mc_padding["B"]
	}

	// Get end-of-text Y position

	currentY := t.y
	// get latest page number

	endpage := t.page
	if resth > 0 {
				skip = endpage - startpage
				tmpresth = resth
				for tmpresth > 0 {
					if skip <= 0 {
										// add a page (or trig AcceptPageBreak() for multicolumn mode)
										t.checkPageBreak(t.pageBreakTrigger + 1)
					}
					if t.num_columns > 1 {
										tmpresth -= t.h - t.y - t.bMargin
					} else {
										tmpresth -= t.h - t.tMargin - t.bMargin
					}
					skip--
				}
				currentY = t.y
				endpage = t.page
	}

	// get latest column

	endcolumn := t.current_column
	if t.num_columns == 0 {
				t.num_columns = 1
	}

	// disable page regions check

	check_page_regions := t.check_page_regions
	t.check_page_regions = false
	// get border modes

	border_start := getBorderMode(border, position := "start", t.opencell)
	border_end := getBorderMode(border, position = "end", t.opencell)
	border_middle := getBorderMode(border, position = "middle", t.opencell)
	// design borders around HTML cells.

	for page := startpage;page <= endpage;page++ {
		// for each page

		ccode = ""
		t.SetPage(page)
		if t.num_columns < 2 {
						// single-column mode
						t.SetX(x)
						t.y = t.tMargin
		}

		// account for margin changes

		if page > startpage {
						if t.rtl && t.pagedim[page]["orm"] != t.pagedim[startpage]["orm"] {
											t.x -= t.pagedim[page]["orm"] - t.pagedim[startpage]["orm"]
						} else if !t.rtl && t.pagedim[page]["olm"] != t.pagedim[startpage]["olm"] {
											t.x += t.pagedim[page]["olm"] - t.pagedim[startpage]["olm"]
						}
		}

		if startpage == endpage {
						// single page
						for column = startcolumn;column <= endcolumn;column++ {
							// for each column
							if column != t.current_column {
													t.SelectColumn(column)
							}
							if t.rtl {
													t.x -= mc_margin["R"]
							} else {
													t.x += mc_margin["L"]
							}
							if startcolumn == endcolumn {
													// single column
													cborder = border
													h = max(h, currentY - oy)
													t.y = oy
							} else if column == startcolumn {
													// first column
													cborder = border_start
													t.y = oy
													h = t.h - t.y - t.bMargin
							} else if column == endcolumn {
													// end column
													cborder = border_end
													h = currentY - t.y
													if resth > h {
																				h = resth
													}
							} else {
													// middle column
													cborder = border_middle
													h = t.h - t.y - t.bMargin
													resth -= h
							}
							ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
						}
						// end for each column
		} else if page == startpage {
						// first page
						for column = startcolumn;column < t.num_columns;column++ {
							// for each column
							if column != t.current_column {
													t.SelectColumn(column)
							}
							if t.rtl {
													t.x -= mc_margin["R"]
							} else {
													t.x += mc_margin["L"]
							}
							if column == startcolumn {
													// first column
													cborder = border_start
													t.y = oy
													h = t.h - t.y - t.bMargin
							} else {
													// middle column
													cborder = border_middle
													h = t.h - t.y - t.bMargin
													resth -= h
							}
							ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
						}
						// end for each column
		} else if page == endpage {
						// last page
						for column = 0;column <= endcolumn;column++ {
							// for each column
							if column != t.current_column {
													t.SelectColumn(column)
							}
							if t.rtl {
													t.x -= mc_margin["R"]
							} else {
													t.x += mc_margin["L"]
							}
							if column == endcolumn {
													// end column
													cborder = border_end
													h = currentY - t.y
													if resth > h {
																				h = resth
													}
							} else {
													// middle column
													cborder = border_middle
													h = t.h - t.y - t.bMargin
													resth -= h
							}
							ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
						}
						// end for each column
		} else {
						// middle page
						for column = 0;column < t.num_columns;column++ {
							// for each column
							t.SelectColumn(column)
							if t.rtl {
													t.x -= mc_margin["R"]
							} else {
													t.x += mc_margin["L"]
							}
							cborder = border_middle
							h = t.h - t.y - t.bMargin
							resth -= h
							ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
						}
						// end for each column
		}

		if cborder || fill {
						offsetlen = len(ccode)
						// draw border and fill
						if t.inxobj {
											// we are inside an XObject template
											if end(t.xobjects[t.xobjid]["transfmrk"]) != false {
																	pagemarkkey = key(t.xobjects[t.xobjid]["transfmrk"])
																	pagemark = t.xobjects[t.xobjid]["transfmrk"][pagemarkkey]
																	t.xobjects[t.xobjid]["transfmrk"][pagemarkkey] += offsetlen
											} else {
																	pagemark = t.xobjects[t.xobjid]["intmrk"]
																	t.xobjects[t.xobjid]["intmrk"] += offsetlen
											}
											pagebuff = t.xobjects[t.xobjid]["outdata"]
											pstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: pagemark})
											pend = Substr(&ParamsSubstr{s: pagebuff, start: pagemark})
											t.xobjects[t.xobjid]["outdata"] = pstart + ccode + pend
						} else {
											if end(t.transfmrk[t.page]) != false {
																	pagemarkkey = key(t.transfmrk[t.page])
																	pagemark = t.transfmrk[t.page][pagemarkkey]
																	t.transfmrk[t.page][pagemarkkey] += offsetlen
											} else if t.inFooter {
																	pagemark = t.footerpos[t.page]
																	t.footerpos[t.page] += offsetlen
											} else {
																	pagemark = t.intmrk[t.page]
																	t.intmrk[t.page] += offsetlen
											}
											pagebuff = t.getPageBuffer(t.page)
											pstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: pagemark})
											pend = Substr(&ParamsSubstr{s: pagebuff, start: pagemark})
											t.setPageBuffer(t.page, pstart + ccode + pend)
						}
		}

	}
	// end for each page

	// restore page regions check

	t.check_page_regions = check_page_regions
	// Get end-of-cell Y position

	currentY = t.GetY()
	// restore previous values

	if t.num_columns > 1 {
				t.SelectColumn()
	} else {
				// restore original margins
				t.lMargin = lMargin
				t.rMargin = rMargin
				if t.page > startpage {
								// check for margin variations between pages (i.e. booklet mode)
								dl = t.pagedim[t.page]["olm"] - t.pagedim[startpage]["olm"]
								dr = t.pagedim[t.page]["orm"] - t.pagedim[startpage]["orm"]
								if dl != 0 || dr != 0 {
													t.lMargin += dl
													t.rMargin += dr
								}
				}
	}

	if ln > 0 {
				// Go to the beginning of the next line
				t.SetY(currentY + mc_margin["B"])
				if ln == 2 {
								t.SetX(x + w + mc_margin["L"] + mc_margin["R"])
				}
	} else {
				// go left or right by case
				t.SetPage(startpage)
				t.y = y
				t.SetX(x + w + mc_margin["L"] + mc_margin["R"])
	}

	t.setContentMark()
	t.cell_padding = prev_cell_padding
	t.cell_margin = prev_cell_margin
	t.clMargin = t.lMargin
	t.crMargin = t.rMargin
	return nl
}

func (t *TCPDF) GetNumLines(txt string, w float64, reseth bool, autopadding bool, cellpadding interface{}, border interface{}) float64 {
		var charWidth interface{}
	var c float64
	w = 0
	reseth = false
	autopadding = true
	cellpadding = null
	border = 0
	if txt == NULL {
				return 0
	}

	if txt == "" {
				// empty string
				return 1
	}

	// adjust internal padding

	prev_cell_padding := t.cell_padding
	prev_lasth := t.lasth
	if IsArray(cellpadding) {
				t.cell_padding = cellpadding
	}

	t.adjustCellPadding(border)
	if empty_string(w) || w <= 0 {
				if t.rtl {
								w = t.x - t.lMargin
				} else {
								w = t.w - t.rMargin - t.x
				}
	}

	wmax := w - t.cell_padding["L"] - t.cell_padding["R"]
	if reseth {
				// reset row height
				t.ResetLastH()
	}

	lines := 1
	sum := 0
	chars := utf8Bidi(UTF8StringToArray(txt, t.isunicode, t.currentFont), txt, t.tmprtl, t.isunicode, t.currentFont)
	charsWidth := t.GetArrStringWidth(chars, "", "", 0, true)
	length := len(chars)
	lastSeparator := -1
	for i := 0;i < length;i++ {
		c = chars[i]
		charWidth = charsWidth[i]
		if c != 160 && c == 173 || PregMatch(&ParamsPregMatch{Pattern: t.re_spaces, Input: unichr(c, t.isunicode)}) == 1 || c == 45 && i > 0 && i < length - 1 && PregMatch(&ParamsPregMatch{Pattern: "/[\p{L}]/" + t.re_space["m"], Input: unichr(chars[i - 1], t.isunicode)}) == 1 && PregMatch(&ParamsPregMatch{Pattern: "/[\p{L}]/" + t.re_space["m"], Input: unichr(chars[i + 1], t.isunicode)}) == 1 {
						lastSeparator = i
		}

		if sum + charWidth > wmax || c == 10 {
						lines++
						if c == 10 {
											lastSeparator = -1
											sum = 0
						} else if lastSeparator != -1 {
											i = lastSeparator
											lastSeparator = -1
											sum = 0
						} else {
											sum = charWidth
						}
		} else {
						sum += charWidth
		}

	}
	if chars[length - 1] == 10 {
				lines--
	}

	t.cell_padding = prev_cell_padding
	t.lasth = prev_lasth
	return lines
}

func (t *TCPDF) GetStringHeight(w float64, txt string, reseth bool, autopadding bool, cellpadding interface{}, border interface{}) float64 {
		reseth = false
	autopadding = true
	cellpadding = null
	border = 0
	// adjust internal padding

	prev_cell_padding := t.cell_padding
	prev_lasth := t.lasth
	if IsArray(cellpadding) {
				t.cell_padding = cellpadding
	}

	t.adjustCellPadding(border)
	lines := t.GetNumLines(txt, w, reseth, autopadding, cellpadding, border)
	height := t.GetCellHeight(lines * t.fontSize, autopadding)
	t.cell_padding = prev_cell_padding
	t.lasth = prev_lasth
	return height
}

func (t *TCPDF) Write(h float64, txt string, link interface{}, fill bool, align string, ln bool, stretch float64, firstline bool, firstblock bool, maxh float64, wadj float64, margin interface{}) interface{} {
		var rtlmode bool
	var shy_char_right string
	var tmpcellpadding map[string]float64
	var linew float64
	var c float64
	var shy_width float64
	var nextstr interface{}
	var endspace float64
	var tmp_shy_replacement_char string
	var tmp_shy_replacement_width float64
	var strrest interface{}
	var startx float64
	var tmpstr interface{}
	var tmparr interface{}
	var talign string
	var arabic bool
	var shy_char_left string
	link = ""
	fill = false
	align = ""
	ln = false
	stretch = 0
	firstline = false
	firstblock = false
	maxh = 0
	wadj = 0
	margin = null
	// check page for no-write regions and adapt page margins if necessary

	list(t.x, t.y) = t.checkPageRegions(h, t.x, t.y)
	if len(txt) == 0 {
				// fix empty text
				txt = " "
	}

	if !IsArray(margin) {
				// set default margins
				margin = t.cell_margin
	}

	// remove carriage returns

	s := strings.ReplaceAll(txt, "\r", "")
	// check if string contains arabic text

	if PregMatch(&ParamsPregMatch{Pattern: uni_RE_PATTERN_ARABIC, Input: s})== 1 {
				arabic = true
	} else {
				arabic = false
	}

	// check if string contains RTL text

	if arabic || t.tmprtl == "R" || PregMatch(&ParamsPregMatch{Pattern: uni_RE_PATTERN_RTL, Input: s}) == 1 {
				rtlmode = true
	} else {
				rtlmode = false
	}

	// get a char width

	chrwidth := t.GetCharWidth(46)
	// dot character

	// get array of unicode values

	chars := UTF8StringToArray(s, t.isunicode, t.currentFont)
	// calculate maximum width for a single character on string

	chrw := t.GetArrStringWidth(chars, "", "", 0, true)
	array_walk(chrw, []interface{}{
		this,
		"getRawCharWidth",
	})
	maxchwidth := ternary(IsArray(chrw) || chrw instanceof Countable && len(chrw) > 0,max(chrw),0)
	// get array of chars

	uchars := UTF8ArrayToUniArray(chars, t.isunicode)
	// get the number of characters

	nb := len(chars)
	// replacement for SHY character (minus symbol)

	shy_replacement := 45
	shy_replacement_char := unichr(shy_replacement, t.isunicode)
	// widht for SHY replacement

	shy_replacement_width := t.GetCharWidth(shy_replacement)
	// page width

	pw := w := t.w - t.lMargin - t.rMargin
	// calculate remaining line width ($w)

	if t.rtl {
				w = t.x - t.lMargin
	} else {
				w = t.w - t.rMargin - t.x
	}

	// max column width

	wmax := w - wadj
	if !firstline {
				wmax -= t.cell_padding["L"] + t.cell_padding["R"]
	}

	if !firstline && chrwidth > wmax || maxchwidth > wmax {
				// the maximum width character do not fit on column
				return ""
	}

	// minimum row height

	row_height := max(h, t.GetCellHeight(t.fontSize))
	// max Y

	maxy := t.y + maxh - max(row_height, h)
	start_page := t.page
	i := 0
	// character position

	j := 0
	// current starting position

	sep := -1
	// position of the last blank space

	prevsep := sep
	// previous separator

	shy := false
	// true if the last blank is a soft hypen (SHY)

	prevshy := shy
	// previous shy mode

	l := 0
	// current string length

	nl := 0
	// number of lines

	linebreak := false
	pc := 0
	// previous character

	// for each character

	for i < nb {
		if maxh > 0 && t.y > maxy {
						break
		}

		// Get the current character

		c = chars[i]
		if c == 10 {
						// 10 = "\n" = new line
						// Explicit line break
						if align == "J" {
											if t.rtl {
																	talign = "R"
											} else {
																	talign = "L"
											}
						} else {
											talign = align
						}
						tmpstr = UniArrSubString(uchars, j, i)
						if firstline {
											startx = t.x
											tmparr = chars[j:i - j]
											if rtlmode {
																	tmparr = utf8Bidi(tmparr, tmpstr, t.tmprtl, t.isunicode, t.currentFont)
											}
											linew = t.GetArrStringWidth(tmparr)
											tmparr = nil
											if t.rtl {
																	t.endlinex = startx - linew
											} else {
																	t.endlinex = startx + linew
											}
											w = linew
											tmpcellpadding = t.cell_padding
											if maxh == 0 {
																	t.SetCellPadding(0)
											}
						}
						if firstblock && t.IsRTLTextDir() {
											tmpstr = t.StringRightTrim(tmpstr)
						}
						// Skip newlines at the beginning of a page or column
						if !Empty(tmpstr) || t.y < t.pageBreakTrigger - row_height {
											t.Cell(w, h, tmpstr, 0, 1, talign, fill, link, stretch)
						}
						tmpstr = nil
						if firstline {
											t.cell_padding = tmpcellpadding
											return UniArrSubString(uchars, i)
						}
						nl++
						j = i + 1
						l = 0
						sep = -1
						prevsep = sep
						shy = false
						// account for margin changes
						if t.y + t.lasth > t.pageBreakTrigger && t.inPageBody() {
											if t.AcceptPageBreak() {
																	if t.rtl {
																								t.x -= margin["R"]
																	} else {
																								t.x += margin["L"]
																	}
																	t.lMargin += margin["L"]
																	t.rMargin += margin["R"]
											}
						}
						w = t.getRemainingWidth()
						wmax = w - t.cell_padding["L"] - t.cell_padding["R"]
		} else {
						// 160 is the non-breaking space.
						// 173 is SHY (Soft Hypen).
						// \p{Z} or \p{Separator}: any kind of Unicode whitespace or invisible separator.
						// \p{Lo} or \p{Other_Letter}: a Unicode letter or ideograph that does not have lowercase and uppercase variants.
						// \p{Lo} is needed because Chinese characters are packed next to each other without spaces in between.
						if c != 160 && c == 173 || PregMatch(&ParamsPregMatch{Pattern: t.re_spaces, Input: unichr(c, t.isunicode)}) == 1 || c == 45 && i < nb - 1 && PregMatch(&ParamsPregMatch{Pattern: "/[\p{L}]/" + t.re_space["m"], Input: unichr(pc, t.isunicode)}) == 1 && PregMatch(&ParamsPregMatch{Pattern: "/[\p{L}]/" + t.re_space["m"], Input: unichr(chars[i + 1], t.isunicode)}) == 1 {
											// update last blank space position
											prevsep = sep
											sep = i
											// check if is a SHY
											if c == 173 || c == 45 {
																	prevshy = shy
																	shy = true
																	if pc == 45 {
																								tmp_shy_replacement_width = 0
																								tmp_shy_replacement_char = ""
																	} else {
																								tmp_shy_replacement_width = shy_replacement_width
																								tmp_shy_replacement_char = shy_replacement_char
																	}
											} else {
																	shy = false
											}
						}
						// update string length
						if t.IsUnicodeFont() && arabic {
											// with bidirectional algorithm some chars may be changed affecting the line length
											// *** very slow ***
											l = t.GetArrStringWidth(utf8Bidi(chars[j:i - j], "", t.tmprtl, t.isunicode, t.currentFont))
						} else {
											l += t.GetCharWidth(c, i + 1 < nb)
						}
						if l > wmax || c == 173 && l + tmp_shy_replacement_width >= wmax {
											if c == 173 && l + tmp_shy_replacement_width > wmax {
																	sep = prevsep
																	shy = prevshy
											}
											// we have reached the end of column
											if sep == -1 {
																	// check if the line was already started
																	if t.rtl && t.x <= t.w - t.rMargin - t.cell_padding["R"] - margin["R"] - chrwidth || !t.rtl && t.x >= t.lMargin + t.cell_padding["L"] + margin["L"] + chrwidth {
																								// print a void cell and go to next line
																								t.Cell(w, h, "", 0, 1)
																								linebreak = true
																								if firstline {
																																return UniArrSubString(uchars, j)
																								}
																	} else {
																								// truncate the word because do not fit on column
																								tmpstr = UniArrSubString(uchars, j, i)
																								if firstline {
																																startx = t.x
																																tmparr = chars[j:i - j]
																																if rtlmode {
																																									tmparr = utf8Bidi(tmparr, tmpstr, t.tmprtl, t.isunicode, t.currentFont)
																																}
																																linew = t.GetArrStringWidth(tmparr)
																																tmparr = nil
																																if t.rtl {
																																									t.endlinex = startx - linew
																																} else {
																																									t.endlinex = startx + linew
																																}
																																w = linew
																																tmpcellpadding = t.cell_padding
																																if maxh == 0 {
																																									t.SetCellPadding(0)
																																}
																								}
																								if firstblock && t.IsRTLTextDir() {
																																tmpstr = t.StringRightTrim(tmpstr)
																								}
																								t.Cell(w, h, tmpstr, 0, 1, align, fill, link, stretch)
																								tmpstr = nil
																								if firstline {
																																t.cell_padding = tmpcellpadding
																																return UniArrSubString(uchars, i)
																								}
																								j = i
																								i--
																	}
											} else {
																	// word wrapping
																	if t.rtl && !firstblock && sep < i {
																								endspace = 1
																	} else {
																								endspace = 0
																	}
																	// check the length of the next string
																	strrest = UniArrSubString(uchars, sep + endspace)
																	nextstr = pregSplit("/" + t.re_space["p"] + "/", t.re_space["m"], t.StringTrim(strrest))
																	if nextstr[0] != nil && t.GetStringWidth(nextstr[0]) > pw {
																								// truncate the word because do not fit on a full page width
																								tmpstr = UniArrSubString(uchars, j, i)
																								if firstline {
																																startx = t.x
																																tmparr = chars[j:i - j]
																																if rtlmode {
																																									tmparr = utf8Bidi(tmparr, tmpstr, t.tmprtl, t.isunicode, t.currentFont)
																																}
																																linew = t.GetArrStringWidth(tmparr)
																																tmparr = nil
																																if t.rtl {
																																									t.endlinex = startx - linew
																																} else {
																																									t.endlinex = startx + linew
																																}
																																w = linew
																																tmpcellpadding = t.cell_padding
																																if maxh == 0 {
																																									t.SetCellPadding(0)
																																}
																								}
																								if firstblock && t.IsRTLTextDir() {
																																tmpstr = t.StringRightTrim(tmpstr)
																								}
																								t.Cell(w, h, tmpstr, 0, 1, align, fill, link, stretch)
																								tmpstr = nil
																								if firstline {
																																t.cell_padding = tmpcellpadding
																																return UniArrSubString(uchars, i)
																								}
																								j = i
																								i--
																	} else {
																								// word wrapping
																								if shy {
																																// add hypen (minus symbol) at the end of the line
																																shy_width = tmp_shy_replacement_width
																																if t.rtl {
																																									shy_char_left = tmp_shy_replacement_char
																																									shy_char_right = ""
																																} else {
																																									shy_char_left = ""
																																									shy_char_right = tmp_shy_replacement_char
																																}
																								} else {
																																shy_width = 0
																																shy_char_left = ""
																																shy_char_right = ""
																								}
																								tmpstr = UniArrSubString(uchars, j, sep + endspace)
																								if firstline {
																																startx = t.x
																																tmparr = chars[j:sep + endspace - j]
																																if rtlmode {
																																									tmparr = utf8Bidi(tmparr, tmpstr, t.tmprtl, t.isunicode, t.currentFont)
																																}
																																linew = t.GetArrStringWidth(tmparr)
																																tmparr = nil
																																if t.rtl {
																																									t.endlinex = startx - linew - shy_width
																																} else {
																																									t.endlinex = startx + linew + shy_width
																																}
																																w = linew
																																tmpcellpadding = t.cell_padding
																																if maxh == 0 {
																																									t.SetCellPadding(0)
																																}
																								}
																								// print the line
																								if firstblock && t.IsRTLTextDir() {
																																tmpstr = t.StringRightTrim(tmpstr)
																								}
																								t.Cell(w, h, shy_char_left + tmpstr + shy_char_right, 0, 1, align, fill, link, stretch)
																								tmpstr = nil
																								if firstline {
																																if chars[sep] == 45 {
																																									endspace += 1
																																}
																																// return the remaining text
																																t.cell_padding = tmpcellpadding
																																return UniArrSubString(uchars, sep + endspace)
																								}
																								i = sep
																								sep = -1
																								shy = false
																								j = i + 1
																	}
											}
											// account for margin changes
											if t.y + t.lasth > t.pageBreakTrigger && t.inPageBody() {
																	if t.AcceptPageBreak() {
																								if t.rtl {
																																t.x -= margin["R"]
																								} else {
																																t.x += margin["L"]
																								}
																								t.lMargin += margin["L"]
																								t.rMargin += margin["R"]
																	}
											}
											w = t.getRemainingWidth()
											wmax = w - t.cell_padding["L"] - t.cell_padding["R"]
											if linebreak {
																	linebreak = false
											} else {
																	nl++
																	l = 0
											}
						}
		}

		// save last character

		pc = c
		i++
	}

	// end while i < nb

	// print last substring (if any)

	if l > 0 {
				switch align {
				case "J":
				case "C":
					{
					break
					}
				case "L":
					{
					if !t.rtl {
										w = l
					}
					break
					}
				case "R":
					{
					if t.rtl {
										w = l
					}
					break
					}
				default:
				}
				tmpstr = UniArrSubString(uchars, j, nb)
				if firstline {
								startx = t.x
								tmparr = chars[j:nb - j]
								if rtlmode {
													tmparr = utf8Bidi(tmparr, tmpstr, t.tmprtl, t.isunicode, t.currentFont)
								}
								linew = t.GetArrStringWidth(tmparr)
								tmparr = nil
								if t.rtl {
													t.endlinex = startx - linew
								} else {
													t.endlinex = startx + linew
								}
								w = linew
								tmpcellpadding = t.cell_padding
								if maxh == 0 {
													t.SetCellPadding(0)
								}
				}
				if firstblock && t.IsRTLTextDir() {
								tmpstr = t.StringRightTrim(tmpstr)
				}
				t.Cell(w, h, tmpstr, 0, ln, align, fill, link, stretch)
				tmpstr = nil
				if firstline {
								t.cell_padding = tmpcellpadding
								return UniArrSubString(uchars, nb)
				}
				nl++
	}

	if firstline {
				return ""
	}

	return nl
}

func (t *TCPDF) getRemainingWidth() float64 {
		list(t.x, t.y) = t.checkPageRegions(0, t.x, t.y)
	if t.rtl {
				return t.x - t.lMargin
	} else {
				return t.w - t.rMargin - t.x
	}

}

func (t *TCPDF) fitBlock(w float64, h float64, x float64, y float64, fitonpage bool) interface{} {
		var maxw float64
	var ratio_wh float64
	fitonpage = false
	if w <= 0 {
				// set maximum width
				w = t.w - t.lMargin - t.rMargin
				if w <= 0 {
								w = 1
				}
	}

	if h <= 0 {
				// set maximum height
				h = t.pageBreakTrigger - t.tMargin
				if h <= 0 {
								h = 1
				}
	}

	// resize the block to be vertically contained on a single page or single column

	if fitonpage || t.autoPageBreak {
				ratio_wh = w / h
				if h > t.pageBreakTrigger - t.tMargin {
								h = t.pageBreakTrigger - t.tMargin
								w = h * ratio_wh
				}
				// resize the block to be horizontally contained on a single page or single column
				if fitonpage {
								maxw = t.w - t.lMargin - t.rMargin
								if w > maxw {
													w = maxw
													h = w / ratio_wh
								}
				}
	}

	// Check whether we need a new page or new column first as this does not fit

	prev_x := t.x
	prev_y := t.y
	if t.checkPageBreak(h, y) || t.y < prev_y {
				y = t.y
				if t.rtl {
								x += prev_x - t.x
				} else {
								x += t.x - prev_x
				}
				t.newline = true
	}

	// resize the block to be contained on the remaining available page or column space

	if fitonpage {
				// fallback to avoid division by zero
				h = ternary(h == 0,1,h)
				ratio_wh = w / h
				if y + h > t.pageBreakTrigger {
								h = t.pageBreakTrigger - y
								w = h * ratio_wh
				}
				if !t.rtl && x + w > t.w - t.rMargin {
								w = t.w - t.rMargin - x
								h = w / ratio_wh
				} else if t.rtl && x - w < t.lMargin {
								w = x - t.lMargin
								h = w / ratio_wh
				}
	}

	return []float64{
		w,
		h,
		x,
		y,
	}
}

func (t *TCPDF) Image(file string, x float64, y float64, w float64, h float64, _type string, link interface{}, align string, resize interface{}, dpi float64, palign string, ismask bool, imgmask interface{}, border interface{}, fitbox interface{}, hidden bool, fitonpage bool, alt bool, altimgs interface{}) interface{} {
		var imgr interface{}
	var img interface{}
	var oldsize interface{}
	var vbh float64
	var tmp 
	var vbox interface{}
	var ohu string
	var imgdata interface{}
	var ximg float64
	var gdfunction string
	var ph float64
	var original_file string
	var regs 
	var oldh float64
	var pw float64
	var fp interface{}
	var oldw float64
	var owu string
	var mtd string
	var tempfile_plain string
	var bx float64
	var tempname interface{}
	var svgtag 
	var tempfile_alpha string
	var wdiff float64
	var vbw float64
	var oh float64
	var ow float64
	var svgimg interface{}
	var info bool
	var hdiff float64
	var by float64
	x = null
	y = null
	w = 0
	h = 0
	_type = ""
	link = ""
	align = ""
	resize = false
	dpi = 300
	palign = ""
	ismask = false
	imgmask = false
	border = 0
	fitbox = false
	hidden = false
	fitonpage = false
	alt = false
	altimgs = []any{}
	if t.state != 2 {
				return false
	}

	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	exurl := ""
	// external streams

	imsize := FALSE
	// Make sure the file variable is not empty or null because accessing $file[0] later

	// results in error when running PHP 7.4

	if Empty(file) {
				return false
	}

	// check if we are passing an image as file or string

	if file[0] == "@" {
				// image from string
				imgdata = Substr(&ParamsSubstr{s: file, start: 1})
	} else {
				// image file
				if file[0] == "*" {
								// image as external stream
								file = Substr(&ParamsSubstr{s: file, start: 1})
								exurl = file
				}
				// check if file exist and it is valid
				if !t.fileExists(file) {
								return false
				}
				if false {
								imsize = []interface{}{
									info["w"],
									info["h"],
								}
				} else if imsize = getimagesize(file) == FALSE && strings.Index(file, "__tcpdf_" + t.file_id + "_img") == FALSE {
								imgdata = t.getCachedFileContents(file)
				}
	}

	if !Empty(imgdata) {
				// copy image to cache
				original_file = file
				file = getObjFilename("img", t.file_id)
				fp = fopenLocal(file, "w")
				if !fp {
								t.Error("Unable to write file: " + file)
				}
				fwrite(fp, imgdata)
				fclose(fp)
				imgdata = nil
				imsize = getimagesize(file)
				if imsize == FALSE {
								unlink(file)
								file = original_file
				}
	}

	if imsize == FALSE {
				if w > 0 && h > 0 {
								// get measures from specified data
								pw = t.GetHTMLUnitToUnits(w, 0, t.pdfunit, true) * t.imgscale * t.k
								ph = t.GetHTMLUnitToUnits(h, 0, t.pdfunit, true) * t.imgscale * t.k
								imsize = []float64{
									pw,
									ph,
								}
				} else {
								t.Error("[Image] Unable to get the size of the image: " + file)
				}
	}

	// file hash

	filehash := md5(file)
	// get original image width and height in pixels

	list(pixw, pixh) = imsize
	// calculate image width and height on document

	if w <= 0 && h <= 0 {
				// convert image size to document unit
				w = t.PixelsToUnits(pixw)
				h = t.PixelsToUnits(pixh)
	} else if w <= 0 {
				w = h * pixw / pixh
	} else if h <= 0 {
				h = w * pixh / pixw
	} else if fitbox != false && w > 0 && h > 0 {
				if len(fitbox) != 2 {
								// set default alignment
								fitbox = "--"
				}
				// scale image dimensions proportionally to fit within the ($w, $h) box
				if w * pixh / h * pixw < 1 {
								// store current height
								oldh = h
								// calculate new height
								h = w * pixh / pixw
								// height difference
								hdiff = oldh - h
								// vertical alignment
								switch strings.ToUpper(fitbox[1]) {
								case "T":
									{
									break
									}
								case "M":
									{
									y += hdiff / 2
									break
									}
								case "B":
									{
									y += hdiff
									break
									}
								}
				} else {
								// store current width
								oldw = w
								// calculate new width
								w = h * pixw / pixh
								// width difference
								wdiff = oldw - w
								// horizontal alignment
								switch strings.ToUpper(fitbox[0]) {
								case "L":
									{
									if t.rtl {
															x -= wdiff
									}
									break
									}
								case "C":
									{
									if t.rtl {
															x -= wdiff / 2
									} else {
															x += wdiff / 2
									}
									break
									}
								case "R":
									{
									if !t.rtl {
															x += wdiff
									}
									break
									}
								}
				}
	}

	// fit the image on available space

	list(w, h, x, y) = t.fitBlock(w, h, x, y, fitonpage)
	// calculate new minimum dimensions in pixels

	neww := round(w * t.k * dpi / t.dpi)
	newh := round(h * t.k * dpi / t.dpi)
	// check if resize is necessary (resize is used only to reduce the image)

	newsize := neww * newh
	pixsize := pixw * pixh
	if IntVal(resize) == 2 {
				resize = true
	} else if newsize >= pixsize {
				resize = false
	}

	// check if image has been already added on document

	newimage := true
	if slices.Contains(t.imagekeys, file) {
				newimage = false
				// get existing image data
				info = t.getImageBuffer(file)
				if strings.Index(file, "__tcpdf_" + t.file_id + "_imgmask_") == FALSE {
								// check if the newer image is larger
								oldsize = info["w"] * info["h"]
								if oldsize < newsize && resize || oldsize < pixsize && !resize {
													newimage = true
								}
				}
	} else if ismask == false && imgmask == false && strings.Index(file, "__tcpdf_" + t.file_id + "_imgmask_") == FALSE {
				// create temp image file (without alpha channel)
				tempfile_plain = K_PATH_CACHE + "__tcpdf_" + t.file_id + "_imgmask_plain_" + filehash
				// create temp alpha file
				tempfile_alpha = K_PATH_CACHE + "__tcpdf_" + t.file_id + "_imgmask_alpha_" + filehash
				// check for cached images
				if slices.Contains(t.imagekeys, tempfile_plain) {
								// get existing image data
								info = t.getImageBuffer(tempfile_plain)
								// check if the newer image is larger
								oldsize = info["w"] * info["h"]
								if oldsize < newsize && resize || oldsize < pixsize && !resize {
													newimage = true
								} else {
													newimage = false
													// embed mask image
													imgmask = t.Image(tempfile_alpha, x, y, w, h, "PNG", "", "", resize, dpi, "", true, false)
													// embed image, masked with previously embedded mask
													return t.Image(tempfile_plain, x, y, w, h, _type, link, align, resize, dpi, palign, false, imgmask)
								}
				}
	}

	if newimage {
				// First use of image, get info
				_type = strings.ToLower(_type)
				if _type == "" {
								_type = getImageFileType(file, imsize)
				} else if _type == "jpg" {
								_type = "jpeg"
				}
				// Specific image handlers (defined on TCPDF_IMAGES CLASS)
				mtd = "_parse" + _type
				// GD image handler function
				gdfunction = "imagecreatefrom" + _type
				info = false
				if method_exists("TCPDF_IMAGES", mtd) && !resize && function_exists(gdfunction) || extension_loaded("imagick") {
								// TCPDF image functions
								info = mtd(file)
								if ismask == false && imgmask == false && strings.Index(file, "__tcpdf_" + t.file_id + "_imgmask_") == FALSE && info == "pngalpha" || info["trns"] != nil && !Empty(info["trns"]) {
													return t.imagePngAlpha(file, x, y, pixw, pixh, w, h, "PNG", link, align, resize, dpi, palign, filehash)
								}
				}
				if info == false && function_exists(gdfunction) {
								func() (err error) {
									defer func() {
										if r := recover(); r != nil {
											err = fmt.Errorf("%v", r)
										}
									}()
									// GD library
									img = gdfunction(file)
									if img != false {
															if resize {
																						imgr = imagecreatetruecolor(neww, newh)
																						if _type == "gif" || _type == "png" {
																														imgr = setGDImageTransparency(imgr, img)
																						}
																						imagecopyresampled(imgr, img, 0, 0, 0, 0, neww, newh, pixw, pixh)
																						img = imgr
															}
															if _type == "gif" || _type == "png" {
																						info = _toPNG(img, getObjFilename("img", t.file_id))
															} else {
																						info = _toJPEG(img, t.jpeg_quality, getObjFilename("img", t.file_id))
															}
									}
								}()
								if err != nil {
									info = false
								}
				}
				if info == false && extension_loaded("imagick") {
								func() (err error) {
									defer func() {
										if r := recover(); r != nil {
											err = fmt.Errorf("%v", r)
										}
									}()
									// ImageMagick library
									img = Imagick()
									if _type == "svg" {
															if file[0] == "@" {
																						// image from string
																						svgimg = Substr(&ParamsSubstr{s: file, start: 1})
															} else {
																						// get SVG file content
																						svgimg = t.getCachedFileContents(file)
															}
															if svgimg != FALSE {
																						// get width and height
																						regs = []interface{}{
																						}
																						if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)<svg([^\>]*)>`, Input: svgimg, Matches: &regs})== 1 {
																														svgtag = regs[1]
																														tmp = []interface{}{
																														}
																														if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+width[\s]*=[\s]*"([^"]*)"`, Input: svgtag, Matches: &tmp})== 1 {
																																							ow = t.GetHTMLUnitToUnits(tmp[1], 1, t.svgunit, false)
																																							owu = fmt.Sprintf("%f", ow * dpi / 72) + t.pdfunit
																																							svgtag = preg_replace("/[\s]+width[\s]*=[\s]*"[^"]*"/si", " width="" + owu + """, svgtag, 1)
																														} else {
																																							ow = w
																														}
																														tmp = []interface{}{
																														}
																														if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+height[\s]*=[\s]*"([^"]*)"`, Input: svgtag, Matches: &tmp})== 1 {
																																							oh = t.GetHTMLUnitToUnits(tmp[1], 1, t.svgunit, false)
																																							ohu = fmt.Sprintf("%f", oh * dpi / 72) + t.pdfunit
																																							svgtag = preg_replace("/[\s]+height[\s]*=[\s]*"[^"]*"/si", " height="" + ohu + """, svgtag, 1)
																														} else {
																																							oh = h
																														}
																														tmp = []interface{}{
																														}
																														if !PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+viewBox[\s]*=[\s]*"[\s]*([0-9\.]+)[\s]+([0-9\.]+)[\s]+([0-9\.]+)[\s]+([0-9\.]+)[\s]*"`, Input: svgtag, Matches: &tmp})== 0 {
																																							vbw = ow * t.imgscale * t.k
																																							vbh = oh * t.imgscale * t.k
																																							vbox = fmt.Sprintf(" viewBox="0 0 %f %f" ", vbw, vbh)
																																							svgtag = vbox + svgtag
																														}
																														svgimg = preg_replace("/<svg([^\>]*)>/si", "<svg" + svgtag + ">", svgimg, 1)
																						}
																						img svgimg
															}
									} else {
															img file
									}
									if resize {
															img neww newh 10 1 false
									}
									img t.jpeg_quality
									img "jpeg"
									tempname = getObjFilename("img", t.file_id)
									img tempname
									info = _parsejpeg(tempname)
									unlink(tempname)
									img
								}()
								if err != nil {
									info = false
								}
				}
				if info == false {
								// unable to process image
								return false
				}
				if ismask {
								// force grayscale
								info["cs"] = "DeviceGray"
				}
				if imgmask != false {
								info["masked"] = imgmask
				}
				if !Empty(exurl) {
								info["exurl"] = exurl
				}
				// array of alternative images
				info["altimgs"] = altimgs
				// add image to document
				info["i"] = t.setImageBuffer(file, info)
	}

	// set alignment

	t.img_rb_x = x + w
	t.img_rb_y = y + h
	// set alignment

	if palign == "L" {
				ximg = t.lMargin
	} else if palign == "C" {
				ximg = t.w + t.lMargin - t.rMargin - w / 2
	} else if palign == "R" {
				ximg = t.w - t.rMargin - w
	} else {
				ximg = ternary(t.rtl,x - w,x)
	}

	if ismask || hidden {
				// image is not displayed
				return info["i"]
	}

	xkimg := ximg * t.k
	if !alt {
				// only non-alternative immages will be set
				t._out(fmt.Sprintf("q %f 0 0 %f %f %f cm /I%u Do Q", w * t.k, h * t.k, xkimg, t.h - y + h * t.k, info["i"]))
	}

	if !Empty(border) {
				bx = t.x
				by = t.y
				t.x = ximg
				if t.rtl {
								t.x += w
				}
				t.y = y
				t.Cell(w, h, "", border, 0, "", 0, "", 0, true)
				t.x = bx
				t.y = by
	}

	if link {
				t.Link(ximg, y, w, h, link, 0)
	}

	// set pointer to align the next text/objects

	switch align {
	case "T":
		{
		t.y = y
		t.x = t.img_rb_x
		break
		}
	case "M":
		{
		t.y = y + round(h / 2)
		t.x = t.img_rb_x
		break
		}
	case "B":
		{
		t.y = t.img_rb_y
		t.x = t.img_rb_x
		break
		}
	case "N":
		{
		t.SetY(t.img_rb_y)
		break
		}
	default:
	}

	t.endlinex = t.img_rb_x
	if t.inxobj {
				// we are inside an XObject template
				t.xobjects[t.xobjid]["images"] = append(t.xobjects[t.xobjid]["images"], info["i"]...)
	}

	return info["i"]
}

func (t *TCPDF) imagePngAlpha(file string, x float64, y float64, wpx float64, hpx float64, w float64, h float64, _type interface{}, link interface{}, align string, resize bool, dpi float64, palign string, filehash string) {
		var img interface{}
	var color interface{}
	var c float64
	var imga interface{}
	var imgalpha interface{}
	var imgplain interface{}
	var alpha interface{}
	var ypx float64
	var xpx float64
	filehash = ""
	// create temp images

	if Empty(filehash) {
				filehash = md5(file)
	}

	// create temp image file (without alpha channel)

	tempfile_plain := K_PATH_CACHE + "__tcpdf_" + t.file_id + "_imgmask_plain_" + filehash
	// create temp alpha file

	tempfile_alpha := K_PATH_CACHE + "__tcpdf_" + t.file_id + "_imgmask_alpha_" + filehash
	parsed := false
	parse_error := ""
	// ImageMagick extension

	if parsed == false && extension_loaded("imagick") {
				func() (err error) {
					defer func() {
						if r := recover(); r != nil {
							err = fmt.Errorf("%v", r)
						}
					}()
					// ImageMagick library
					img = Imagick()
					img file
					// clone image object
					imga = objclone(img)
					// extract alpha channel
					if method_exists(img, "setImageAlphaChannel") && defined("Imagick::ALPHACHANNEL_EXTRACT") {
										img Imagick ALPHACHANNEL_EXTRACT
					} else {
										img 8
										// 8 = (imagick::CHANNEL_ALPHA | imagick::CHANNEL_OPACITY | imagick::CHANNEL_MATTE);
										img true
					}
					img "png"
					img tempfile_alpha
					// remove alpha channel
					if method_exists(imga, "setImageMatte") {
										imga false
					} else {
										imga 39
										// 39 = (imagick::CHANNEL_ALL & ~(imagick::CHANNEL_ALPHA | imagick::CHANNEL_OPACITY | imagick::CHANNEL_MATTE));
					}
					imga "png"
					imga tempfile_plain
					parsed = true
				}()
				if err != nil {
					// Imagemagick fails, try with GD
					parse_error = "Imagick library error: " + e
				}
	}

	// GD extension

	if parsed == false && function_exists("imagecreatefrompng") {
				func() (err error) {
					defer func() {
						if r := recover(); r != nil {
							err = fmt.Errorf("%v", r)
						}
					}()
					// generate images
					img = imagecreatefrompng(file)
					imgalpha = imagecreate(wpx, hpx)
					// generate gray scale palette (0 -> 255)
					for c = 0;c < 256;c++ {
						ImageColorAllocate(imgalpha, c, c, c)
					}
					// extract alpha channel
					for xpx = 0;xpx < wpx;xpx++ {
						for ypx = 0;ypx < hpx;ypx++ {
							color = imagecolorat(img, xpx, ypx)
							// get and correct gamma color
							alpha = t.getGDgamma(img, color)
							imagesetpixel(imgalpha, float64(xpx), float64(ypx), float64(alpha))
						}
					}
					imagepng(imgalpha, tempfile_alpha)
					imagedestroy(imgalpha)
					// extract image without alpha channel
					imgplain = imagecreatetruecolor(wpx, hpx)
					imagecopy(imgplain, img, 0, 0, 0, 0, wpx, hpx)
					imagepng(imgplain, tempfile_plain)
					imagedestroy(imgplain)
					parsed = true
				}()
				if err != nil {
					// GD fails
					parse_error = "GD library error: " + e
				}
	}

	if parsed == false {
				if Empty(parse_error) {
								t.Error("TCPDF requires the Imagick or GD extension to handle PNG images with alpha channel.")
				} else {
								t.Error(parse_error)
				}
	}

	// embed mask image

	imgmask := t.Image(tempfile_alpha, x, y, w, h, "PNG", "", "", resize, dpi, "", true, false)
	// embed image, masked with previously embedded mask

	t.Image(tempfile_plain, x, y, w, h, _type, link, align, resize, dpi, palign, false, imgmask)
}

func (t *TCPDF) getGDgamma(img interface{}, c float64) {
		var colors float64
	if !t.gdgammacache["#" + c] != nil {
				colors = imagecolorsforindex(img, c)
				// GD alpha is only 7 bit (0 -> 127)
				t.gdgammacache["#" + c] = float64(127 - colors["alpha"] / 127 * 255)
				// correct gamma
				t.gdgammacache["#" + c] = float64(pow(t.gdgammacache["#" + c] / 255, 2.2) * 255)
				// store the latest values on cache to improve performances
				if len(t.gdgammacache) > 8 {
								// remove one element from the cache array
								array_shift(t.gdgammacache)
				}
	}

	return t.gdgammacache["#" + c]
}

func (t *TCPDF) Ln(h float64, cell bool) {
		var cellpadding float64
	h = null
	cell = false
	if t.num_columns > 1 && t.y == t.columns[t.current_column]["y"] && t.columns[t.current_column]["x"] != nil && t.x == t.columns[t.current_column]["x"] {
				// revove vertical space from the top of the column
				return
	}

	if cell {
				if t.rtl {
								cellpadding = t.cell_padding["R"]
				} else {
								cellpadding = t.cell_padding["L"]
				}
	} else {
				cellpadding = 0
	}

	if t.rtl {
				t.x = t.w - t.rMargin - cellpadding
	} else {
				t.x = t.lMargin + cellpadding
	}

	if empty_string(h) {
				h = t.lasth
	}

	t.y += h
	t.newline = true
}

func (t *TCPDF) GetX() float64 {
		// Get x position

	if t.rtl {
				return t.w - t.x
	} else {
				return t.x
	}

}

func (t *TCPDF) GetAbsX() float64 {
		return t.x
}

func (t *TCPDF) GetY() float64 {
		return t.y
}

func (t *TCPDF) SetX(x float64, rtloff bool) {
		rtloff = false
	x = FloatVal(x)
	if !rtloff && t.rtl {
				if x >= 0 {
								t.x = t.w - x
				} else {
								t.x = abs(x)
				}
	} else {
				if x >= 0 {
								t.x = x
				} else {
								t.x = t.w + x
				}
	}

	if t.x < 0 {
				t.x = 0
	}

	if t.x > t.w {
				t.x = t.w
	}

}

func (t *TCPDF) SetY(y float64, resetx bool, rtloff bool) {
		resetx = true
	rtloff = false
	y = FloatVal(y)
	if resetx {
				// reset x
				if !rtloff && t.rtl {
								t.x = t.w - t.rMargin
				} else {
								t.x = t.lMargin
				}
	}

	if y >= 0 {
				t.y = y
	} else {
				t.y = t.h + y
	}

	if t.y < 0 {
				t.y = 0
	}

	if t.y > t.h {
				t.y = t.h
	}

}

func (t *TCPDF) SetXY(x float64, y float64, rtloff bool) {
		rtloff = false
	t.SetY(y, false, rtloff)
	t.SetX(x, rtloff)
}

func (t *TCPDF) SetAbsX(x float64) {
		t.x = FloatVal(x)
}

func (t *TCPDF) SetAbsY(y float64) {
		t.y = FloatVal(y)
}

func (t *TCPDF) SetAbsXY(x float64, y float64) {
		t.SetAbsX(x)
	t.SetAbsY(y)
}

func (t *TCPDF) Output(name string, dest string) string {
		var tempsign interface{}
	var pdfdoc_length interface{}
	var tempdoc interface{}
	var byterange interface{}
	var byte_range 
	var byterange_string_len interface{}
	var tmparr interface{}
	var signature string
	var f interface{}
	var pdfdoc interface{}
	name = "doc.pdf"
	dest = "I"
	// Output PDF to some destination

	// Finish document if necessary

	if t.state < 3 {
				t.Close()
	}

	// Normalize parameters

	if is_bool(dest) {
				dest = ternary(dest,"D","F")
	}

	dest = strings.ToUpper(dest)
	if t.sign {
				// *** apply digital signature to the document ***
				// get the document content
				pdfdoc = t.getBuffer()
				// remove last newline
				pdfdoc = Substr(&ParamsSubstr{s: pdfdoc, start: 0, length: -1})
				// remove filler space
				byterange_string_len = len(byterange_string)
				// define the ByteRange
				byte_range = []interface{}{
				}
				byte_range[0] = 0
				byte_range[1] = strings.Index(pdfdoc, byterange_string) + byterange_string_len + 10
				byte_range[2] = byte_range[1] + t.signature_max_length + 2
				byte_range[3] = len(pdfdoc) - byte_range[2]
				pdfdoc = Substr(&ParamsSubstr{s: pdfdoc, start: 0, length: byte_range[1]}) + Substr(&ParamsSubstr{s: pdfdoc, start: byte_range[2]})
				// replace the ByteRange
				byterange = fmt.Sprintf("/ByteRange[0 %u %u %u]", byte_range[1], byte_range[2], byte_range[3])
				byterange += str_repeat(" ", byterange_string_len - len(byterange))
				pdfdoc = strings.ReplaceAll(pdfdoc, byterange_string, byterange)
				// write the document to a temporary folder
				tempdoc = getObjFilename("doc", t.file_id)
				f = fopenLocal(tempdoc, "wb")
				if !f {
								t.Error("Unable to create temporary file: " + tempdoc)
				}
				pdfdoc_length = len(pdfdoc)
				fwrite(f, pdfdoc, pdfdoc_length)
				fclose(f)
				// get digital signature via openssl library
				tempsign = getObjFilename("sig", t.file_id)
				if Empty(t.signature_data["extracerts"]) {
								openssl_pkcs7_sign(tempdoc, tempsign, t.signature_data["signcert"], []{
									t.signature_data["privkey"],
									t.signature_data["password"],
								}, []interface{}{
								}, PKCS7_BINARY | PKCS7_DETACHED)
				} else {
								openssl_pkcs7_sign(tempdoc, tempsign, t.signature_data["signcert"], []{
									t.signature_data["privkey"],
									t.signature_data["password"],
								}, []interface{}{
								}, PKCS7_BINARY | PKCS7_DETACHED, t.signature_data["extracerts"])
				}
				// read signature
				signature = file_get_contents(tempsign)
				// extract signature
				signature = Substr(&ParamsSubstr{s: signature, start: pdfdoc_length})
				signature = Substr(&ParamsSubstr{s: signature, start: strings.Index(signature, "%%EOF\n\n------") + 13})
				tmparr = strings.Split("\n\n", signature)
				signature = tmparr[1]
				// decode signature
				signature = base64_decode(strings.TrimSpace(signature))
				// add TSA timestamp to signature
				signature = t.applyTSA(signature)
				// convert signature to hex
				signature = current(unpack("H*", signature))
				signature = str_pad(signature, t.signature_max_length, "0")
				// Add signature to the document
				t.buffer = Substr(&ParamsSubstr{s: pdfdoc, start: 0, length: byte_range[1]}) + "<" + signature + ">" + Substr(&ParamsSubstr{s: pdfdoc, start: byte_range[1]})
				t.bufferlen = len(t.buffer)
	}

	switch dest {
	case "I":
		{
		// Send PDF to the standard output

		if ob_get_contents() {
						t.Error("Some data has already been output, can\'t send PDF file")
		}

		if php_sapi_name() != "cli" {
						// send output to a browser
						header("Content-Type: application/pdf")
						if headers_sent() {
											t.Error("Some data has already been output to browser, can\'t send PDF file")
						}
						header("Cache-Control: private, must-revalidate, post-check=0, pre-check=0, max-age=1")
						// header('Cache-Control: public, must-revalidate, max-age=0');
						// HTTP/1.1
						header("Pragma: public")
						header("Expires: Sat, 26 Jul 1997 05:00:00 GMT")
						// Date in the past
						header("Last-Modified: " + gmdate("D, d M Y H:i:s") + " GMT")
						header("Content-Disposition: inline; filename="" + rawurlencode(basename(name)) + ""; " + "filename*=UTF-8\'\'" + rawurlencode(basename(name)))
						sendOutputData(t.getBuffer(), t.bufferlen)
		} else {
						fmt.Println .getBuffer() 
		}

		break
		}
	case "D":
		{
		// download PDF as file

		if ob_get_contents() {
						t.Error("Some data has already been output, can\'t send PDF file")
		}

		header("Content-Description: File Transfer")
		if headers_sent() {
						t.Error("Some data has already been output to browser, can\'t send PDF file")
		}

		header("Cache-Control: private, must-revalidate, post-check=0, pre-check=0, max-age=1")
		// header('Cache-Control: public, must-revalidate, max-age=0');

		// HTTP/1.1

		header("Pragma: public")
		header("Expires: Sat, 26 Jul 1997 05:00:00 GMT")
		// Date in the past

		header("Last-Modified: " + gmdate("D, d M Y H:i:s") + " GMT")
		// force download dialog

		if strings.Index(php_sapi_name(), "cgi") == false {
						header("Content-Type: application/force-download")
						header("Content-Type: application/octet-stream", false)
						header("Content-Type: application/download", false)
						header("Content-Type: application/pdf", false)
		} else {
						header("Content-Type: application/pdf")
		}

		// use the Content-Disposition header to supply a recommended filename

		header("Content-Disposition: attachment; filename="" + rawurlencode(basename(name)) + ""; " + "filename*=UTF-8\'\'" + rawurlencode(basename(name)))
		header("Content-Transfer-Encoding: binary")
		sendOutputData(t.getBuffer(), t.bufferlen)
		break
		}
	case "F":
	case "FI":
	case "FD":
		{
		// save PDF to a local file

		f = fopenLocal(name, "wb")
		if !f {
						t.Error("Unable to create output file: " + name)
		}

		fwrite(f, t.getBuffer(), t.bufferlen)
		fclose(f)
		if dest == "FI" {
						// send headers to browser
						header("Content-Type: application/pdf")
						header("Cache-Control: private, must-revalidate, post-check=0, pre-check=0, max-age=1")
						// header('Cache-Control: public, must-revalidate, max-age=0');
						// HTTP/1.1
						header("Pragma: public")
						header("Expires: Sat, 26 Jul 1997 05:00:00 GMT")
						// Date in the past
						header("Last-Modified: " + gmdate("D, d M Y H:i:s") + " GMT")
						header("Content-Disposition: inline; filename="" + basename(name) + """)
						sendOutputData(file_get_contents(name), filesize(name))
		} else if dest == "FD" {
						// send headers to browser
						if ob_get_contents() {
											t.Error("Some data has already been output, can\'t send PDF file")
						}
						header("Content-Description: File Transfer")
						if headers_sent() {
											t.Error("Some data has already been output to browser, can\'t send PDF file")
						}
						header("Cache-Control: private, must-revalidate, post-check=0, pre-check=0, max-age=1")
						header("Pragma: public")
						header("Expires: Sat, 26 Jul 1997 05:00:00 GMT")
						// Date in the past
						header("Last-Modified: " + gmdate("D, d M Y H:i:s") + " GMT")
						// force download dialog
						if strings.Index(php_sapi_name(), "cgi") == false {
											header("Content-Type: application/force-download")
											header("Content-Type: application/octet-stream", false)
											header("Content-Type: application/download", false)
											header("Content-Type: application/pdf", false)
						} else {
											header("Content-Type: application/pdf")
						}
						// use the Content-Disposition header to supply a recommended filename
						header("Content-Disposition: attachment; filename="" + basename(name) + """)
						header("Content-Transfer-Encoding: binary")
						sendOutputData(file_get_contents(name), filesize(name))
		}

		break
		}
	case "E":
		{
		// return PDF as base64 mime multi-part email attachment (RFC 2045)

		retval := "Content-Type: application/pdf;" + "\r\n"
		retval += " name="" + name + """ + "\r\n"
		retval += "Content-Transfer-Encoding: base64" + "\r\n"
		retval += "Content-Disposition: attachment;" + "\r\n"
		retval += " filename="" + name + """ + "\r\n\r\n"
		retval += chunk_split(base64_encode(t.getBuffer()), 76, "\r\n")
		return retval
		}
	case "S":
		{
		// returns PDF as a string

		return t.getBuffer()
		}
	default:
	}

	return ""
}

func (t *TCPDF) _destroy(destroyall bool, preserve_objcopy bool) {
		var handle interface{}
	var val string
	var file_name interface{}
	destroyall = false
	preserve_objcopy = false
	if cleaned_ids[t.file_id] != nil {
				destroyall = false
	}

	if destroyall && !preserve_objcopy && t.file_id != nil {
				cleaned_ids[t.file_id] = true
				// remove all temporary files
				if handle = opendir(K_PATH_CACHE) {
								for false !== file_name = readdir(handle) {
									if strings.Index(file_name, "__tcpdf_" + t.file_id + "_") == 0 {
															unlink(K_PATH_CACHE + file_name)
									}
								}
								closedir(handle)
				}
				if t.imagekeys != nil {
								for _, file := range t.imagekeys {
									if strings.Index(file, K_PATH_CACHE) == 0 && file_exists(file) {
															unlink(file)
									}
								}
				}
	}

	preserve := []string{
		"file_id",
		"state",
		"bufferlen",
		"buffer",
		"cached_files",
		"imagekeys",
		"sign",
		"signature_data",
		"signature_max_length",
		"byterange_string",
		"tsa_timestamp",
		"tsa_data",
	}
	for _, val := range array_keys(get_object_vars(this)) {
		if destroyall || !slices.Contains(preserve, val) {
						if !preserve_objcopy || val != "objcopy" && val != "file_id" && t. != nil {
											t. = nil
						}
		}

	}

}

func (t *TCPDF) _dochecks() {
		// Check for locale-related bug

	if 1.1 == 1 {
				t.Error("Don\'t alter the locale before including class file")
	}

	// Check for decimal separator

	if fmt.Sprintf("%.1F", 1.0) != "1.0" {
				setlocale(LC_NUMERIC, "C")
	}

}

func (t *TCPDF) getInternalPageNumberAliases(a string) interface{} {
		a = ""
	alias := []interface{}{
	}
	// build array of Unicode + ASCII variants (the order is important)

	alias = map[string]{
		"u": []interface{}{
		},
		"a": []interface{}{
		},
	}
	u := "{" + a + "}"
	alias["u"] = append(alias["u"], _escape(u)...)
	if t.isunicode {
				alias["u"] = append(alias["u"], _escape(UTF8ToLatin1(u, t.isunicode, t.currentFont))...)
				alias["u"] = append(alias["u"], _escape(utf8StrRev(u, false, t.tmprtl, t.isunicode, t.currentFont))...)
				alias["a"] = append(alias["a"], _escape(UTF8ToLatin1(a, t.isunicode, t.currentFont))...)
				alias["a"] = append(alias["a"], _escape(utf8StrRev(a, false, t.tmprtl, t.isunicode, t.currentFont))...)
	}

	alias["a"] = append(alias["a"], _escape(a)...)
	return alias
}

func (t *TCPDF) getAllInternalPageNumberAliases() interface{} {
		basic_alias := []interface{}{
		alias_tot_pages,
		alias_num_page,
		alias_group_tot_pages,
		alias_group_num_page,
		alias_right_shift,
	}
	pnalias := []interface{}{
	}
	for k, a := range basic_alias {
		pnalias[k] = t.getInternalPageNumberAliases(a)
	}

	return pnalias
}

func (t *TCPDF) replaceRightShiftPageNumAliases(page string, aliases interface{}, diff float64) string {
		var a interface{}
	var startnum float64
	var shift interface{}
	var chrdiff interface{}
	var ratio interface{}
	var aa interface{}
	var endnum interface{}
	var pos interface{}
	for _type, alias := range aliases {
		for _, a := range alias {
			// find position of compensation factor

			startnum = strings.Index(a, ":") + 1
			a = Substr(&ParamsSubstr{s: a, start: 0, length: startnum})
			if pos = strings.Index(page, a) != false {
								// end of alias
								endnum = strings.Index(page, "}")
								// string to be replaced
								aa = Substr(&ParamsSubstr{s: page, start: pos, length: endnum - pos + 1})
								// get compensation factor
								ratio = Substr(&ParamsSubstr{s: page, start: pos + startnum, length: endnum - pos - startnum})
								ratio = preg_replace("/[^0-9\.]/", "", ratio)
								ratio = FloatVal(ratio)
								if _type == "u" {
														chrdiff = floor(diff + 12 * ratio)
														shift = str_repeat(" ", chrdiff)
														shift = UTF8ToUTF16BE(shift, false, t.isunicode, t.currentFont)
								} else {
														chrdiff = floor(diff + 11 * ratio)
														shift = str_repeat(" ", chrdiff)
								}
								page = strings.ReplaceAll(page, aa, shift)
			}

		}

	}

	return page
}

func (t *TCPDF) setPageBoxTypes(boxes interface{}) {
		t.page_boxes = []interface{}{
	}
	for _, box := range boxes {
		if slices.Contains(pageboxes, box) {
						page_boxes = append(page_boxes, box...)
		}

	}

}

func (t *TCPDF) _putpages() {
		var p interface{}
	var dashes float64
	var gdiff float64
	var pngu interface{}
	var pagelen interface{}
	var temppage interface{}
	var color float64
	var png_num_chars interface{}
	var pnga interface{}
	var pdiff float64
	var pnp_num_chars interface{}
	var pnpu interface{}
	var pnpa interface{}
	var out string
	var replace 
	filter := ternary(t.compress,"/Filter /FlateDecode ","")
	// get internal aliases for page numbers

	pnalias := t.getAllInternalPageNumberAliases()
	num_pages := t.numpages
	ptpa := formatPageNumber(t.starting_page_number + num_pages - 1)
	ptpu := UTF8ToUTF16BE(ptpa, false, t.isunicode, t.currentFont)
	ptp_num_chars := t.GetNumChars(ptpa)
	pagegroupnum := 0
	groupnum := 0
	ptgu := 1
	ptga := 1
	ptg_num_chars := 1
	for n := 1;n <= num_pages;n++ {
		// get current page

		temppage = t.getPageBuffer(n)
		pagelen = len(temppage)
		// set replacements for total pages number

		pnpa = formatPageNumber(t.starting_page_number + n - 1)
		pnpu = UTF8ToUTF16BE(pnpa, false, t.isunicode, t.currentFont)
		pnp_num_chars = t.GetNumChars(pnpa)
		pdiff = 0
		// difference used for right shift alignment of page numbers

		gdiff = 0
		// difference used for right shift alignment of page group numbers

		if !Empty(t.pagegroups) {
						if t.newpagegroup[n] != nil {
											pagegroupnum = 0
											groupnum++
											ptga = formatPageNumber(t.pagegroups[groupnum])
											ptgu = UTF8ToUTF16BE(ptga, false, t.isunicode, t.currentFont)
											ptg_num_chars = t.GetNumChars(ptga)
						}
						pagegroupnum++
						pnga = formatPageNumber(pagegroupnum)
						pngu = UTF8ToUTF16BE(pnga, false, t.isunicode, t.currentFont)
						png_num_chars = t.GetNumChars(pnga)
						// replace page numbers
						replace = []interface{}{
						}
						replace = append(replace, []interface{}{
							ptgu,
							ptg_num_chars,
							9,
							pnalias[2]["u"],
						}...)
						replace = append(replace, []interface{}{
							ptga,
							ptg_num_chars,
							7,
							pnalias[2]["a"],
						}...)
						replace = append(replace, []interface{}{
							pngu,
							png_num_chars,
							9,
							pnalias[3]["u"],
						}...)
						replace = append(replace, []interface{}{
							pnga,
							png_num_chars,
							7,
							pnalias[3]["a"],
						}...)
						list(temppage, gdiff) = replacePageNumAliases(temppage, replace, gdiff)
		}

		// replace page numbers

		replace = []interface{}{
		}
		replace = append(replace, []interface{}{
			ptpu,
			ptp_num_chars,
			9,
			pnalias[0]["u"],
		}...)
		replace = append(replace, []interface{}{
			ptpa,
			ptp_num_chars,
			7,
			pnalias[0]["a"],
		}...)
		replace = append(replace, []interface{}{
			pnpu,
			pnp_num_chars,
			9,
			pnalias[1]["u"],
		}...)
		replace = append(replace, []interface{}{
			pnpa,
			pnp_num_chars,
			7,
			pnalias[1]["a"],
		}...)
		list(temppage, pdiff) = replacePageNumAliases(temppage, replace, pdiff)
		// replace right shift alias

		temppage = t.replaceRightShiftPageNumAliases(temppage, pnalias[4], max(pdiff, gdiff))
		// replace EPS marker

		temppage = strings.ReplaceAll(temppage, t.epsmarker, "")
		// Page

		t.page_obj_id[n] = t._newobj()
		out = "<<"
		out += " /Type /Page"
		out += " /Parent 1 0 R"
		if Empty(t.signature_data["approval"]) || t.signature_data["approval"] != "A" {
						out += " /LastModified " + t._datestring(0, t.doc_modification_timestamp)
		}

		out += " /Resources 2 0 R"
		for _, box := range t.page_boxes {
			out += " /" + box
			out += fmt.Sprintf(" [%f %f %f %f]", t.pagedim[n][box]["llx"], t.pagedim[n][box]["lly"], t.pagedim[n][box]["urx"], t.pagedim[n][box]["ury"])
		}

		if t.pagedim[n]["BoxColorInfo"] != nil && !Empty(t.pagedim[n]["BoxColorInfo"]) {
						out += " /BoxColorInfo <<"
						for _, box := range t.page_boxes {
							if t.pagedim[n]["BoxColorInfo"][box] != nil {
													out += " /" + box + " <<"
													if t.pagedim[n]["BoxColorInfo"][box]["C"] != nil {
																				color = t.pagedim[n]["BoxColorInfo"][box]["C"]
																				out += " /C ["
																				out += fmt.Sprintf(" %f %f %f", color[0] / 255, color[1] / 255, color[2] / 255)
																				out += " ]"
													}
													if t.pagedim[n]["BoxColorInfo"][box]["W"] != nil {
																				out += " /W " + t.pagedim[n]["BoxColorInfo"][box]["W"] * t.k
													}
													if t.pagedim[n]["BoxColorInfo"][box]["S"] != nil {
																				out += " /S /" + t.pagedim[n]["BoxColorInfo"][box]["S"]
													}
													if t.pagedim[n]["BoxColorInfo"][box]["D"] != nil {
																				dashes = t.pagedim[n]["BoxColorInfo"][box]["D"]
																				out += " /D ["
																				for _, dash := range dashes {
																					out += fmt.Sprintf(" %f", dash * t.k)
																				}
																				out += " ]"
													}
													out += " >>"
							}
						}
						out += " >>"
		}

		out += " /Contents " + t.n + 1 + " 0 R"
		out += " /Rotate " + t.pagedim[n]["Rotate"]
		if !t.pdfa_mode || t.pdfa_version >= 2 {
						out += " /Group << /Type /Group /S /Transparency /CS /DeviceRGB >>"
		}

		if t.pagedim[n]["trans"] != nil && !Empty(t.pagedim[n]["trans"]) {
						// page transitions
						if t.pagedim[n]["trans"]["Dur"] != nil {
											out += " /Dur " + t.pagedim[n]["trans"]["Dur"]
						}
						out += " /Trans <<"
						out += " /Type /Trans"
						if t.pagedim[n]["trans"]["S"] != nil {
											out += " /S /" + t.pagedim[n]["trans"]["S"]
						}
						if t.pagedim[n]["trans"]["D"] != nil {
											out += " /D " + t.pagedim[n]["trans"]["D"]
						}
						if t.pagedim[n]["trans"]["Dm"] != nil {
											out += " /Dm /" + t.pagedim[n]["trans"]["Dm"]
						}
						if t.pagedim[n]["trans"]["M"] != nil {
											out += " /M /" + t.pagedim[n]["trans"]["M"]
						}
						if t.pagedim[n]["trans"]["Di"] != nil {
											out += " /Di " + t.pagedim[n]["trans"]["Di"]
						}
						if t.pagedim[n]["trans"]["SS"] != nil {
											out += " /SS " + t.pagedim[n]["trans"]["SS"]
						}
						if t.pagedim[n]["trans"]["B"] != nil {
											out += " /B " + t.pagedim[n]["trans"]["B"]
						}
						out += " >>"
		}

		out += t._getannotsrefs(n)
		out += " /PZ " + t.pagedim[n]["PZ"]
		out += " >>"
		out += "\n" + "endobj"
		t._out(out)
		// Page content

		p = ternary(t.compress,gzcompress(temppage),temppage)
		t._newobj()
		p = t._getrawstream(p)
		t._out("<<" + filter + "/Length " + len(p) + ">> stream" + "\n" + p + "\n" + "endstream" + "\n" + "endobj")
	}
	// Pages root

	out = t._getobj(1) + "\n"
	out += "<< /Type /Pages /Kids ["
	for _, page_obj := range t.page_obj_id {
		out += " " + page_obj + " 0 R"
	}

	out += " ] /Count " + num_pages + " >>"
	out += "\n" + "endobj"
	t._out(out)
}

func (t *TCPDF) _getannotsrefs(n float64) string {
		if !t.pageAnnots[n] != nil || len(t.empty_signature_appearance) > 0 || t.sign && t.signature_data["cert_type"] != nil {
				return ""
	}

	out := " /Annots ["
	if t.pageAnnots[n] != nil {
				for key, val := range t.pageAnnots[n] {
					if !slices.Contains(t.radio_groups, val["n"]) {
										out += " " + val["n"] + " 0 R"
					}
				}
				// add radiobutton groups
				if t.radiobutton_groups[n] != nil {
								for key, data := range t.radiobutton_groups[n] {
									if data["n"] != nil {
															out += " " + data["n"] + " 0 R"
									}
								}
				}
	}

	if t.sign && n == t.signature_appearance["page"] && t.signature_data["cert_type"] != nil {
				// set reference for signature object
				out += " " + t.sig_obj_id + " 0 R"
	}

	if !Empty(t.empty_signature_appearance) {
				for _, esa := range t.empty_signature_appearance {
					if esa["page"] == n {
										// set reference for empty signature objects
										out += " " + esa["objid"] + " 0 R"
					}
				}
	}

	out += " ]"
	return out
}

func (t *TCPDF) _putannotsobjs() {
		var flag float64
	var states []string
	var hasStateModel interface{}
	var markups []string
	var a float64
	var annots string
	var if_sw []string
	var filename string
	var iconsapp []string
	var fval float64
	var pl float64
	var annot_obj_id 
	var optval interface{}
	var t float64
	var tfit []string
	var statemodels []string
	var jsa string
	var b float64
	var formfield bool
	var if_s []string
	var tmp interface{}
	var parsedUrl interface{}
	var lineendings []string
	var ft []string
	var rect interface{}
	var d float64
	var info interface{}
	var hmode []string
	var bstyles []string
	var c float64
	var r float64
	var hmodes []string
	var hasState interface{}
	var apsobjid interface{}
	var defval string
	var l float64
	var dest string
	var radio_button_obj_id 
	// reset object counter

	for n := 1;n <= t.numpages;n++ {
		if t.pageAnnots[n] != nil {
						// set page annotations
						for key, pl := range t.pageAnnots[n] {
							annot_obj_id = t.pageAnnots[n][key]["n"]
							// create annotation object for grouping radiobuttons
							if t.radiobutton_groups[n][pl["txt"]] != nil && IsArray(t.radiobutton_groups[n][pl["txt"]]) {
													radio_button_obj_id = t.radiobutton_groups[n][pl["txt"]]["n"]
													annots = "<<"
													annots += " /Type /Annot"
													annots += " /Subtype /Widget"
													annots += " /Rect [0 0 0 0]"
													if t.radiobutton_groups[n][pl["txt"]]["#readonly#"] {
																				// read only
																				annots += " /F 68"
																				annots += " /Ff 49153"
													} else {
																				annots += " /F 4"
																				// default print for PDF/A
																				annots += " /Ff 49152"
													}
													annots += " /T " + t._datastring(pl["txt"], radio_button_obj_id)
													if pl["opt"]["tu"] != nil && is_string(pl["opt"]["tu"]) {
																				annots += " /TU " + t._datastring(pl["opt"]["tu"], radio_button_obj_id)
													}
													annots += " /FT /Btn"
													annots += " /Kids ["
													defval = ""
													for key, data := range t.radiobutton_groups[n][pl["txt"]] {
														if data["kid"] != nil {
																						annots += " " + data["kid"] + " 0 R"
																						if data["def"] != "Off" {
																															defval = data["def"]
																						}
														}
													}
													annots += " ]"
													if !Empty(defval) {
																				annots += " /V /" + defval
													}
													annots += " >>"
													t._out(t._getobj(radio_button_obj_id) + "\n" + annots + "\n" + "endobj")
													form_obj_id = append(form_obj_id, radio_button_obj_id...)
													// store object id to be used on Parent entry of Kids
													t.radiobutton_groups[n][pl["txt"]] = radio_button_obj_id
							}
							formfield = false
							pl["opt"] = array_change_key_case(pl["opt"], CASE_LOWER)
							a = pl["x"] * t.k
							b = t.pagedim[n]["h"] - pl["y"] + pl["h"] * t.k
							c = pl["w"] * t.k
							d = pl["h"] * t.k
							rect = fmt.Sprintf("%f %f %f %f", a, b, a + c, b + d)
							// create new annotation object
							annots = "<</Type /Annot"
							annots += " /Subtype /" + pl["opt"]["subtype"]
							annots += " /Rect [" + rect + "]"
							ft = []string{
								"Btn",
								"Tx",
								"Ch",
								"Sig",
							}
							if pl["opt"]["ft"] != nil && slices.Contains(ft, pl["opt"]["ft"]) {
													annots += " /FT /" + pl["opt"]["ft"]
													formfield = true
							}
							if pl["opt"]["subtype"] != "Link" {
													annots += " /Contents " + t._textstring(pl["txt"], annot_obj_id)
							}
							annots += " /P " + t.page_obj_id[n] + " 0 R"
							annots += " /NM " + t._datastring(fmt.Sprintf("%04u-%04u", n, key), annot_obj_id)
							annots += " /M " + t._datestring(annot_obj_id, t.doc_modification_timestamp)
							if pl["opt"]["f"] != nil {
													fval = 0
													if IsArray(pl["opt"]["f"]) {
																				for _, f := range pl["opt"]["f"] {
																					switch strings.ToLower(f) {
																					case "invisible":
																						{
																						fval += 1 < <
																						0
																						break
																						}
																					case "hidden":
																						{
																						fval += 1 < <
																						1
																						break
																						}
																					case "print":
																						{
																						fval += 1 < <
																						2
																						break
																						}
																					case "nozoom":
																						{
																						fval += 1 < <
																						3
																						break
																						}
																					case "norotate":
																						{
																						fval += 1 < <
																						4
																						break
																						}
																					case "noview":
																						{
																						fval += 1 < <
																						5
																						break
																						}
																					case "readonly":
																						{
																						fval += 1 < <
																						6
																						break
																						}
																					case "locked":
																						{
																						fval += 1 < <
																						8
																						break
																						}
																					case "togglenoview":
																						{
																						fval += 1 < <
																						9
																						break
																						}
																					case "lockedcontents":
																						{
																						fval += 1 < <
																						10
																						break
																						}
																					default:
																					}
																				}
													} else {
																				fval = IntVal(pl["opt"]["f"])
													}
							} else {
													fval = 4
							}
							if t.pdfa_mode {
													// force print flag for PDF/A mode
													fval |= 4
							}
							annots += " /F " + IntVal(fval)
							if pl["opt"]["as"] != nil && is_string(pl["opt"]["as"]) {
													annots += " /AS /" + pl["opt"]["as"]
							}
							if pl["opt"]["ap"] != nil {
													// appearance stream
													annots += " /AP <<"
													if IsArray(pl["opt"]["ap"]) {
																				for apmode, apdef := range pl["opt"]["ap"] {
																					// $apmode can be: n = normal; r = rollover; d = down;
																					annots += " /" + strings.ToUpper(apmode)
																					if IsArray(apdef) {
																														annots += " <<"
																														for apstate, stream := range apdef {
																															// reference to XObject that define the appearance for this mode-state
																															apsobjid = t._putAPXObject(c, d, stream)
																															annots += " /" + apstate + " " + apsobjid + " 0 R"
																														}
																														annots += " >>"
																					} else {
																														// reference to XObject that define the appearance for this mode
																														apsobjid = t._putAPXObject(c, d, apdef)
																														annots += " " + apsobjid + " 0 R"
																					}
																				}
													} else {
																				annots += pl["opt"]["ap"]
													}
													annots += " >>"
							}
							if pl["opt"]["bs"] != nil && IsArray(pl["opt"]["bs"]) {
													annots += " /BS <<"
													annots += " /Type /Border"
													if pl["opt"]["bs"]["w"] != nil {
																				annots += " /W " + IntVal(pl["opt"]["bs"]["w"])
													}
													bstyles = []string{
														"S",
														"D",
														"B",
														"I",
														"U",
													}
													if pl["opt"]["bs"]["s"] != nil && slices.Contains(bstyles, pl["opt"]["bs"]["s"]) {
																				annots += " /S /" + pl["opt"]["bs"]["s"]
													}
													if pl["opt"]["bs"]["d"] != nil && IsArray(pl["opt"]["bs"]["d"]) {
																				annots += " /D ["
																				for _, cord := range pl["opt"]["bs"]["d"] {
																					annots += " " + IntVal(cord)
																				}
																				annots += "]"
													}
													annots += " >>"
							} else {
													annots += " /Border ["
													if pl["opt"]["border"] != nil && len(pl["opt"]["border"]) >= 3 {
																				annots += IntVal(pl["opt"]["border"][0]) + " "
																				annots += IntVal(pl["opt"]["border"][1]) + " "
																				annots += IntVal(pl["opt"]["border"][2])
																				if pl["opt"]["border"][3] != nil && IsArray(pl["opt"]["border"][3]) {
																												annots += " ["
																												for _, dash := range pl["opt"]["border"][3] {
																													annots += IntVal(dash) + " "
																												}
																												annots += "]"
																				}
													} else {
																				annots += "0 0 0"
													}
													annots += "]"
							}
							if pl["opt"]["be"] != nil && IsArray(pl["opt"]["be"]) {
													annots += " /BE <<"
													bstyles = []string{
														"S",
														"C",
													}
													if pl["opt"]["be"]["s"] != nil && slices.Contains(bstyles, pl["opt"]["be"]["s"]) {
																				annots += " /S /" + pl["opt"]["bs"]["s"]
													} else {
																				annots += " /S /S"
													}
													if pl["opt"]["be"]["i"] != nil && pl["opt"]["be"]["i"] >= 0 && pl["opt"]["be"]["i"] <= 2 {
																				annots += " /I " + fmt.Sprintf(" %f", pl["opt"]["be"]["i"])
													}
													annots += ">>"
							}
							if pl["opt"]["c"] != nil && IsArray(pl["opt"]["c"]) && !Empty(pl["opt"]["c"]) {
													annots += " /C " + getColorStringFromArray(pl["opt"]["c"])
							}
							// $annots .= ' /StructParent ';
							// $annots .= ' /OC ';
							markups = []string{
								"text",
								"freetext",
								"line",
								"square",
								"circle",
								"polygon",
								"polyline",
								"highlight",
								"underline",
								"squiggly",
								"strikeout",
								"stamp",
								"caret",
								"ink",
								"fileattachment",
								"sound",
							}
							if slices.Contains(markups, strings.ToLower(pl["opt"]["subtype"])) {
													// this is a markup type
													if pl["opt"]["t"] != nil && is_string(pl["opt"]["t"]) {
																				annots += " /T " + t._textstring(pl["opt"]["t"], annot_obj_id)
													}
													// $annots .= ' /Popup ';
													if pl["opt"]["ca"] != nil {
																				annots += " /CA " + fmt.Sprintf("%f", FloatVal(pl["opt"]["ca"]))
													}
													if pl["opt"]["rc"] != nil {
																				annots += " /RC " + t._textstring(pl["opt"]["rc"], annot_obj_id)
													}
													annots += " /CreationDate " + t._datestring(annot_obj_id, t.doc_creation_timestamp)
													// $annots .= ' /IRT ';
													if pl["opt"]["subj"] != nil {
																				annots += " /Subj " + t._textstring(pl["opt"]["subj"], annot_obj_id)
													}
													// $annots .= ' /RT ';
													// $annots .= ' /IT ';
													// $annots .= ' /ExData ';
							}
							lineendings = []string{
								"Square",
								"Circle",
								"Diamond",
								"OpenArrow",
								"ClosedArrow",
								"None",
								"Butt",
								"ROpenArrow",
								"RClosedArrow",
								"Slash",
							}
							// Annotation types
							switch strings.ToLower(pl["opt"]["subtype"]) {
							case "text":
								{
								if pl["opt"]["open"] != nil {
															annots += " /Open " + ternary(strings.ToLower(pl["opt"]["open"]) == "true","true","false")
								}
								iconsapp = []string{
									"Comment",
									"Help",
									"Insert",
									"Key",
									"NewParagraph",
									"Note",
									"Paragraph",
								}
								if pl["opt"]["name"] != nil && slices.Contains(iconsapp, pl["opt"]["name"]) {
															annots += " /Name /" + pl["opt"]["name"]
								} else {
															annots += " /Name /Note"
								}
								hasStateModel = pl["opt"]["statemodel"] != nil
								hasState = pl["opt"]["state"] != nil
								statemodels = []string{
									"Marked",
									"Review",
								}
								if !hasStateModel && !hasState {
															break
								}
								if hasStateModel && slices.Contains(statemodels, pl["opt"]["statemodel"]) {
															annots += " /StateModel /" + pl["opt"]["statemodel"]
								} else {
															pl["opt"]["statemodel"] = "Marked"
															annots += " /StateModel /" + pl["opt"]["statemodel"]
								}
								if pl["opt"]["statemodel"] == "Marked" {
															states = []string{
																"Accepted",
																"Unmarked",
															}
								} else {
															states = []string{
																"Accepted",
																"Rejected",
																"Cancelled",
																"Completed",
																"None",
															}
								}
								if hasState && slices.Contains(states, pl["opt"]["state"]) {
															annots += " /State /" + pl["opt"]["state"]
								} else {
															if pl["opt"]["statemodel"] == "Marked" {
																							annots += " /State /Unmarked"
															} else {
																							annots += " /State /None"
															}
								}
								break
								}
							case "link":
								{
								if is_string(pl["txt"]) && !Empty(pl["txt"]) {
															if pl["txt"][0] == "#" {
																							// internal destination
																							annots += " /A <</S /GoTo /D /" + encodeNameObject(Substr(&ParamsSubstr{s: pl["txt"], start: 1})) + ">>"
															} else if pl["txt"][0] == "%" {
																							// embedded PDF file
																							filename = basename(Substr(&ParamsSubstr{s: pl["txt"], start: 1}))
																							annots += " /A << /S /GoToE /D [0 /Fit] /NewWindow true /T << /R /C /P " + n - 1 + " /A " + t.embeddedfiles[filename]["a"] + " >> >>"
															} else if pl["txt"][0] == "*" {
																							// embedded generic file
																							filename = basename(Substr(&ParamsSubstr{s: pl["txt"], start: 1}))
																							jsa = "var D=event.target.doc;var MyData=D.dataObjects;for (var i in MyData) if (MyData[i].path=="" + filename + "") D.exportDataObject( { cName : MyData[i].name, nLaunch : 2});"
																							annots += " /A << /S /JavaScript /JS " + t._textstring(jsa, annot_obj_id) + ">>"
															} else {
																							parsedUrl = parse_url(pl["txt"])
																							if Empty(parsedUrl["scheme"]) && !Empty(parsedUrl["path"]) && strings.ToLower(Substr(&ParamsSubstr{s: parsedUrl["path"], start: -4})) == ".pdf" {
																																// relative link to a PDF file
																																dest = "[0 /Fit]"
																																// default page 0
																																if !Empty(parsedUrl["fragment"]) {
																																										// check for named destination
																																										tmp = strings.Split("=", parsedUrl["fragment"])
																																										dest = "(" + ternary(len(tmp) == 2,tmp[1],tmp[0]) + ")"
																																}
																																annots += " /A <</S /GoToR /D " + dest + " /F " + t._datastring(t.Unhtmlentities(parsedUrl["path"]), annot_obj_id) + " /NewWindow true>>"
																							} else {
																																// external URI link
																																annots += " /A <</S /URI /URI " + t._datastring(t.Unhtmlentities(pl["txt"]), annot_obj_id) + ">>"
																							}
															}
								} else if t.links[pl["txt"]] != nil {
															// internal link ID
															l = t.links[pl["txt"]]
															if t.page_obj_id[l["p"]] != nil {
																							annots += fmt.Sprintf(" /Dest [%u 0 R /XYZ 0 %f null]", t.page_obj_id[l["p"]], t.pagedim[l["p"]]["h"] - l["y"] * t.k)
															}
								}
								hmodes = []string{
									"N",
									"I",
									"O",
									"P",
								}
								if pl["opt"]["h"] != nil && slices.Contains(hmodes, pl["opt"]["h"]) {
															annots += " /H /" + pl["opt"]["h"]
								} else {
															annots += " /H /I"
								}
								// $annots .= ' /PA ';
								// $annots .= ' /Quadpoints ';
								break
								}
							case "freetext":
								{
								if pl["opt"]["da"] != nil && !Empty(pl["opt"]["da"]) {
															annots += " /DA " + t._datastring(pl["opt"]["da"])
								}
								if pl["opt"]["q"] != nil && pl["opt"]["q"] >= 0 && pl["opt"]["q"] <= 2 {
															annots += " /Q " + IntVal(pl["opt"]["q"])
								}
								if pl["opt"]["rc"] != nil {
															annots += " /RC " + t._textstring(pl["opt"]["rc"], annot_obj_id)
								}
								if pl["opt"]["ds"] != nil {
															annots += " /DS " + t._textstring(pl["opt"]["ds"], annot_obj_id)
								}
								if pl["opt"]["cl"] != nil && IsArray(pl["opt"]["cl"]) {
															annots += " /CL ["
															for _, cl := range pl["opt"]["cl"] {
																annots += fmt.Sprintf("%f ", cl * t.k)
															}
															annots += "]"
								}
								tfit = []string{
									"FreeText",
									"FreeTextCallout",
									"FreeTextTypeWriter",
								}
								if pl["opt"]["it"] != nil && slices.Contains(tfit, pl["opt"]["it"]) {
															annots += " /IT /" + pl["opt"]["it"]
								}
								if pl["opt"]["rd"] != nil && IsArray(pl["opt"]["rd"]) {
															l = pl["opt"]["rd"][0] * t.k
															r = pl["opt"]["rd"][1] * t.k
															t = pl["opt"]["rd"][2] * t.k
															b = pl["opt"]["rd"][3] * t.k
															annots += " /RD [" + fmt.Sprintf("%f %f %f %f", l, r, t, b) + "]"
								}
								if pl["opt"]["le"] != nil && slices.Contains(lineendings, pl["opt"]["le"]) {
															annots += " /LE /" + pl["opt"]["le"]
								}
								break
								}
							case "line":
								{
								break
								}
							case "square":
								{
								break
								}
							case "circle":
								{
								break
								}
							case "polygon":
								{
								break
								}
							case "polyline":
								{
								break
								}
							case "highlight":
								{
								break
								}
							case "underline":
								{
								break
								}
							case "squiggly":
								{
								break
								}
							case "strikeout":
								{
								break
								}
							case "stamp":
								{
								break
								}
							case "caret":
								{
								break
								}
							case "ink":
								{
								break
								}
							case "popup":
								{
								break
								}
							case "fileattachment":
								{
								if t.pdfa_mode && t.pdfa_version != 3 {
															// embedded files are not allowed in PDF/A mode version 1 and 2
															break
								}
								if !pl["opt"]["fs"] != nil {
															break
								}
								filename = basename(pl["opt"]["fs"])
								if t.embeddedfiles[filename]["f"] != nil {
															annots += " /FS " + t.embeddedfiles[filename]["f"] + " 0 R"
															iconsapp = []string{
																"Graph",
																"Paperclip",
																"PushPin",
																"Tag",
															}
															if pl["opt"]["name"] != nil && slices.Contains(iconsapp, pl["opt"]["name"]) {
																							annots += " /Name /" + pl["opt"]["name"]
															} else {
																							annots += " /Name /PushPin"
															}
															// index (zero-based) of the annotation in the Annots array of this page
															t.embeddedfiles[filename]["a"] = key
								}
								break
								}
							case "sound":
								{
								if !pl["opt"]["fs"] != nil {
															break
								}
								filename = basename(pl["opt"]["fs"])
								if t.embeddedfiles[filename]["f"] != nil {
															// ... TO BE COMPLETED ...
															// /R /C /B /E /CO /CP
															annots += " /Sound " + t.embeddedfiles[filename]["f"] + " 0 R"
															iconsapp = []string{
																"Speaker",
																"Mic",
															}
															if pl["opt"]["name"] != nil && slices.Contains(iconsapp, pl["opt"]["name"]) {
																							annots += " /Name /" + pl["opt"]["name"]
															} else {
																							annots += " /Name /Speaker"
															}
								}
								break
								}
							case "movie":
								{
								break
								}
							case "widget":
								{
								hmode = []string{
									"N",
									"I",
									"O",
									"P",
									"T",
								}
								if pl["opt"]["h"] != nil && slices.Contains(hmode, pl["opt"]["h"]) {
															annots += " /H /" + pl["opt"]["h"]
								}
								if pl["opt"]["mk"] != nil && IsArray(pl["opt"]["mk"]) && !Empty(pl["opt"]["mk"]) {
															annots += " /MK <<"
															if pl["opt"]["mk"]["r"] != nil {
																							annots += " /R " + pl["opt"]["mk"]["r"]
															}
															if pl["opt"]["mk"]["bc"] != nil && IsArray(pl["opt"]["mk"]["bc"]) {
																							annots += " /BC " + getColorStringFromArray(pl["opt"]["mk"]["bc"])
															}
															if pl["opt"]["mk"]["bg"] != nil && IsArray(pl["opt"]["mk"]["bg"]) {
																							annots += " /BG " + getColorStringFromArray(pl["opt"]["mk"]["bg"])
															}
															if pl["opt"]["mk"]["ca"] != nil {
																							annots += " /CA " + pl["opt"]["mk"]["ca"]
															}
															if pl["opt"]["mk"]["rc"] != nil {
																							annots += " /RC " + pl["opt"]["mk"]["rc"]
															}
															if pl["opt"]["mk"]["ac"] != nil {
																							annots += " /AC " + pl["opt"]["mk"]["ac"]
															}
															if pl["opt"]["mk"]["i"] != nil {
																							info = t.getImageBuffer(pl["opt"]["mk"]["i"])
																							if info != false {
																																annots += " /I " + info["n"] + " 0 R"
																							}
															}
															if pl["opt"]["mk"]["ri"] != nil {
																							info = t.getImageBuffer(pl["opt"]["mk"]["ri"])
																							if info != false {
																																annots += " /RI " + info["n"] + " 0 R"
																							}
															}
															if pl["opt"]["mk"]["ix"] != nil {
																							info = t.getImageBuffer(pl["opt"]["mk"]["ix"])
																							if info != false {
																																annots += " /IX " + info["n"] + " 0 R"
																							}
															}
															if pl["opt"]["mk"]["if"] != nil && IsArray(pl["opt"]["mk"]["if"]) && !Empty(pl["opt"]["mk"]["if"]) {
																							annots += " /IF <<"
																							if_sw = []string{
																								"A",
																								"B",
																								"S",
																								"N",
																							}
																							if pl["opt"]["mk"]["if"]["sw"] != nil && slices.Contains(if_sw, pl["opt"]["mk"]["if"]["sw"]) {
																																annots += " /SW /" + pl["opt"]["mk"]["if"]["sw"]
																							}
																							if_s = []string{
																								"A",
																								"P",
																							}
																							if pl["opt"]["mk"]["if"]["s"] != nil && slices.Contains(if_s, pl["opt"]["mk"]["if"]["s"]) {
																																annots += " /S /" + pl["opt"]["mk"]["if"]["s"]
																							}
																							if pl["opt"]["mk"]["if"]["a"] != nil && IsArray(pl["opt"]["mk"]["if"]["a"]) && !Empty(pl["opt"]["mk"]["if"]["a"]) {
																																annots += fmt.Sprintf(" /A [%f %f]", pl["opt"]["mk"]["if"]["a"][0], pl["opt"]["mk"]["if"]["a"][1])
																							}
																							if pl["opt"]["mk"]["if"]["fb"] != nil && pl["opt"]["mk"]["if"]["fb"] {
																																annots += " /FB true"
																							}
																							annots += ">>"
															}
															if pl["opt"]["mk"]["tp"] != nil && pl["opt"]["mk"]["tp"] >= 0 && pl["opt"]["mk"]["tp"] <= 6 {
																							annots += " /TP " + IntVal(pl["opt"]["mk"]["tp"])
															}
															annots += ">>"
								}
								// end MK
								// --- Entries for field dictionaries ---
								if t.radiobutton_groups[n][pl["txt"]] != nil {
															// set parent
															annots += " /Parent " + t.radiobutton_groups[n][pl["txt"]] + " 0 R"
								}
								if pl["opt"]["t"] != nil && is_string(pl["opt"]["t"]) {
															annots += " /T " + t._datastring(pl["opt"]["t"], annot_obj_id)
								}
								if pl["opt"]["tu"] != nil && is_string(pl["opt"]["tu"]) {
															annots += " /TU " + t._datastring(pl["opt"]["tu"], annot_obj_id)
								}
								if pl["opt"]["tm"] != nil && is_string(pl["opt"]["tm"]) {
															annots += " /TM " + t._datastring(pl["opt"]["tm"], annot_obj_id)
								}
								if pl["opt"]["ff"] != nil {
															if IsArray(pl["opt"]["ff"]) {
																							// array of bit settings
																							flag = 0
																							for _, val := range pl["opt"]["ff"] {
																								flag += 1 < <
																								val - 1
																							}
															} else {
																							flag = IntVal(pl["opt"]["ff"])
															}
															annots += " /Ff " + flag
								}
								if pl["opt"]["maxlen"] != nil {
															annots += " /MaxLen " + IntVal(pl["opt"]["maxlen"])
								}
								if pl["opt"]["v"] != nil {
															annots += " /V"
															if IsArray(pl["opt"]["v"]) {
																							for _, optval := range pl["opt"]["v"] {
																								if is_float(optval) {
																																		optval = fmt.Sprintf("%f", optval)
																								}
																								annots += " " + optval
																							}
															} else {
																							annots += " " + t._textstring(pl["opt"]["v"], annot_obj_id)
															}
								}
								if pl["opt"]["dv"] != nil {
															annots += " /DV"
															if IsArray(pl["opt"]["dv"]) {
																							for _, optval := range pl["opt"]["dv"] {
																								if is_float(optval) {
																																		optval = fmt.Sprintf("%f", optval)
																								}
																								annots += " " + optval
																							}
															} else {
																							annots += " " + t._textstring(pl["opt"]["dv"], annot_obj_id)
															}
								}
								if pl["opt"]["rv"] != nil {
															annots += " /RV"
															if IsArray(pl["opt"]["rv"]) {
																							for _, optval := range pl["opt"]["rv"] {
																								if is_float(optval) {
																																		optval = fmt.Sprintf("%f", optval)
																								}
																								annots += " " + optval
																							}
															} else {
																							annots += " " + t._textstring(pl["opt"]["rv"], annot_obj_id)
															}
								}
								if pl["opt"]["a"] != nil && !Empty(pl["opt"]["a"]) {
															annots += " /A << " + pl["opt"]["a"] + " >>"
								}
								if pl["opt"]["aa"] != nil && !Empty(pl["opt"]["aa"]) {
															annots += " /AA << " + pl["opt"]["aa"] + " >>"
								}
								if pl["opt"]["da"] != nil && !Empty(pl["opt"]["da"]) {
															annots += " /DA " + t._datastring(pl["opt"]["da"])
								}
								if pl["opt"]["q"] != nil && pl["opt"]["q"] >= 0 && pl["opt"]["q"] <= 2 {
															annots += " /Q " + IntVal(pl["opt"]["q"])
								}
								if pl["opt"]["opt"] != nil && IsArray(pl["opt"]["opt"]) && !Empty(pl["opt"]["opt"]) {
															annots += " /Opt ["
															for _, copt := range pl["opt"]["opt"] {
																if IsArray(copt) {
																									annots += " [" + t._textstring(copt[0], annot_obj_id) + " " + t._textstring(copt[1], annot_obj_id) + "]"
																} else {
																									annots += " " + t._textstring(copt, annot_obj_id)
																}
															}
															annots += "]"
								}
								if pl["opt"]["ti"] != nil {
															annots += " /TI " + IntVal(pl["opt"]["ti"])
								}
								if pl["opt"]["i"] != nil && IsArray(pl["opt"]["i"]) && !Empty(pl["opt"]["i"]) {
															annots += " /I ["
															for _, copt := range pl["opt"]["i"] {
																annots += IntVal(copt) + " "
															}
															annots += "]"
								}
								break
								}
							case "screen":
								{
								break
								}
							case "printermark":
								{
								break
								}
							case "trapnet":
								{
								break
								}
							case "watermark":
								{
								break
								}
							case "3d":
								{
								break
								}
							default:
							}
							annots += ">>"
							// create new annotation object
							t._out(t._getobj(annot_obj_id) + "\n" + annots + "\n" + "endobj")
							if formfield && !t.radiobutton_groups[n][pl["txt"]] != nil {
													// store reference of form object
													form_obj_id = append(form_obj_id, annot_obj_id...)
							}
						}
		}

	}
	// end for each page

}

func (t *TCPDF) _putAPXObject(w float64, h float64, stream string) float64 {
		w = 0
	h = 0
	stream = ""
	stream = strings.TrimSpace(stream)
	out := t._getobj() + "\n"
	t.xobjects["AX" + t.n] = map[string]float64{
		"n": t.n,
	}
	out += "<<"
	out += " /Type /XObject"
	out += " /Subtype /Form"
	out += " /FormType 1"
	if t.compress {
				stream = gzcompress(stream)
				out += " /Filter /FlateDecode"
	}

	rect := fmt.Sprintf("%f %f", w, h)
	out += " /BBox [0 0 " + rect + "]"
	out += " /Matrix [1 0 0 1 0 0]"
	out += " /Resources 2 0 R"
	stream = t._getrawstream(stream)
	out += " /Length " + len(stream)
	out += " >>"
	out += " stream" + "\n" + stream + "\n" + "endstream"
	out += "\n" + "endobj"
	t._out(out)
	return t.n
}

func (t *TCPDF) _putfonts() {
		var fdv interface{}
	var name interface{}
	var header bool
	var fontfile interface{}
	var mtd string
	var _type interface{}
	var out string
	var info interface{}
	var compressed bool
	var font interface{}
	var i float64
	var s string
	var subsetchars 
	var stream interface{}
	var fontinfo interface{}
	nf := t.n
	for _, diff := range t.diffs {
		// Encodings

		t._newobj()
		t._out("<< /Type /Encoding /BaseEncoding /WinAnsiEncoding /Differences [" + diff + "] >>" + "\n" + "endobj")
	}

	for file, info := range t.fontFiles {
		// search and get font file to embedd

		fontfile = getFontFullPath(file, info["fontdir"])
		if !empty_string(fontfile) {
						font = file_get_contents(fontfile)
						compressed = Substr(&ParamsSubstr{s: file, start: -2}) == ".z"
						if !compressed && info["length2"] != nil {
											header = ord(font[0]) == 128
											if header {
																	// strip first binary header
																	font = Substr(&ParamsSubstr{s: font, start: 6})
											}
											if header && ord(font[info["length1"]]) == 128 {
																	// strip second binary header
																	font = Substr(&ParamsSubstr{s: font, start: 0, length: info["length1"]}) + Substr(&ParamsSubstr{s: font, start: info["length1"] + 6})
											}
						} else if info["subset"] && !compressed || compressed && function_exists("gzcompress") {
											if compressed {
																	// uncompress font
																	font = gzuncompress(font)
											}
											// merge subset characters
											subsetchars = []interface{}{
											}
											// used chars
											for _, fontkey := range info["fontkeys"] {
												fontinfo = t.getFontBuffer(fontkey)
												subsetchars += fontinfo["subsetchars"]
											}
											// rebuild a font subset
											font = _getTrueTypeFontSubset(font, subsetchars)
											// calculate new font length
											info["length1"] = len(font)
											if compressed {
																	// recompress font
																	font = gzcompress(font)
											}
						}
						t._newobj()
						t.fontFiles[file]["n"] = t.n
						stream = t._getrawstream(font)
						out = "<< /Length " + len(stream)
						if compressed {
											out += " /Filter /FlateDecode"
						}
						out += " /Length1 " + info["length1"]
						if info["length2"] != nil {
											out += " /Length2 " + info["length2"] + " /Length3 0"
						}
						out += " >>"
						out += " stream" + "\n" + stream + "\n" + "endstream"
						out += "\n" + "endobj"
						t._out(out)
		}

	}

	for _, k := range t.fontkeys {
		// Font objects

		font = t.getFontBuffer(k)
		_type = font["type"]
		name = font["name"]
		if _type == "core" {
						// standard core font
						out = t._getobj(t.font_obj_ids[k]) + "\n"
						out += "<</Type /Font"
						out += " /Subtype /Type1"
						out += " /BaseFont /" + name
						out += " /Name /F" + font["i"]
						if strings.ToLower(name) != "symbol" && strings.ToLower(name) != "zapfdingbats" {
											out += " /Encoding /WinAnsiEncoding"
						}
						if k == "helvetica" {
											// add default font for annotations
											t.annotation_fonts[k] = font["i"]
						}
						out += " >>"
						out += "\n" + "endobj"
						t._out(out)
		} else if _type == "Type1" || _type == "TrueType" {
						// additional Type1 or TrueType font
						out = t._getobj(t.font_obj_ids[k]) + "\n"
						out += "<</Type /Font"
						out += " /Subtype /" + _type
						out += " /BaseFont /" + name
						out += " /Name /F" + font["i"]
						out += " /FirstChar 32 /LastChar 255"
						out += " /Widths " + t.n + 1 + " 0 R"
						out += " /FontDescriptor " + t.n + 2 + " 0 R"
						if font["enc"] {
											if font["diff"] != nil {
																	out += " /Encoding " + nf + font["diff"] + " 0 R"
											} else {
																	out += " /Encoding /WinAnsiEncoding"
											}
						}
						out += " >>"
						out += "\n" + "endobj"
						t._out(out)
						// Widths
						t._newobj()
						s = "["
						for i = 32;i < 256;i++ {
							if font["cw"][i] != nil {
													s += font["cw"][i] + " "
							} else {
													s += font["dw"] + " "
							}
						}
						s += "]"
						s += "\n" + "endobj"
						t._out(s)
						// Descriptor
						t._newobj()
						s = "<</Type /FontDescriptor /FontName /" + name
						for fdk, fdv := range font["desc"] {
							if is_float(fdv) {
													fdv = fmt.Sprintf("%f", fdv)
							}
							s += " /" + fdk + " " + fdv + ""
						}
						if !empty_string(font["file"]) {
											s += " /FontFile" + ternary(_type == "Type1","","2") + " " + t.fontFiles[font["file"]]["n"] + " 0 R"
						}
						s += ">>"
						s += "\n" + "endobj"
						t._out(s)
		} else {
						// additional types
						mtd = "_put" + strings.ToLower(_type)
						if !method_exists(this, mtd) {
											t.Error("Unsupported font type: " + _type)
						}
						t.(font)
		}

	}

}

func (t *TCPDF) _puttruetypeunicode(font interface{}) {
		var fontfile interface{}
	var ctgfile interface{}
	var value interface{}
	var subtag interface{}
	fontname := ""
	if font.(map[string]interface{})["subset"].(bool) {
				// change name for font subsetting
				subtag = fmt.Sprintf("%06u", font["i"])
				subtag = strtr(subtag, "0123456789", "ABCDEFGHIJ")
				fontname += subtag + "+"
	}

	fontname += font["name"]
	// Type0 Font

	// A composite font composed of other fonts, organized hierarchically

	out := t._getobj(t.font_obj_ids[font["fontkey"]]) + "\n"
	out += "<< /Type /Font"
	out += " /Subtype /Type0"
	out += " /BaseFont /" + fontname
	out += " /Name /F" + font["i"]
	out += " /Encoding /" + font["enc"]
	out += " /ToUnicode " + t.n + 1 + " 0 R"
	out += " /DescendantFonts [" + t.n + 2 + " 0 R]"
	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
	// ToUnicode map for Identity-H

	stream := uni_identity_h
	// ToUnicode Object

	t._newobj()
	stream = ternary(t.compress,gzcompress(stream),stream)
	filter := ternary(t.compress,"/Filter /FlateDecode ","")
	stream = t._getrawstream(stream)
	t._out("<<" + filter + "/Length " + len(stream) + ">> stream" + "\n" + stream + "\n" + "endstream" + "\n" + "endobj")
	// CIDFontType2

	// A CIDFont whose glyph descriptions are based on TrueType font technology

	oid := t._newobj()
	out = "<< /Type /Font"
	out += " /Subtype /CIDFontType2"
	out += " /BaseFont /" + fontname
	// A dictionary containing entries that define the character collection of the CIDFont.

	cidinfo := "/Registry " + t._datastring(font["cidinfo"]["Registry"], oid)
	cidinfo += " /Ordering " + t._datastring(font["cidinfo"]["Ordering"], oid)
	cidinfo += " /Supplement " + font["cidinfo"]["Supplement"]
	out += " /CIDSystemInfo << " + cidinfo + " >>"
	out += " /FontDescriptor " + t.n + 1 + " 0 R"
	out += " /DW " + font["dw"]
	// default width

	out += "\n" + _putfontwidths(font, 0)
	if font["ctg"] != nil && !empty_string(font["ctg"]) {
				out += "\n" + "/CIDToGIDMap " + t.n + 2 + " 0 R"
	}

	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
	// Font descriptor

	// A font descriptor describing the CIDFont default metrics other than its glyph widths

	t._newobj()
	out = "<< /Type /FontDescriptor"
	out += " /FontName /" + fontname
	for key, value := range font["desc"] {
		if is_float(value) {
						value = fmt.Sprintf("%f", value)
		}

		out += " /" + key + " " + value
	}

	fontdir := false
	if !empty_string(font["file"]) {
				// A stream containing a TrueType font
				out += " /FontFile2 " + t.fontFiles[font["file"]]["n"] + " 0 R"
				fontdir = t.fontFiles[font["file"]]["fontdir"]
	}

	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
	if font["ctg"] != nil && !empty_string(font["ctg"]) {
				t._newobj()
				// Embed CIDToGIDMap
				// A specification of the mapping from CIDs to glyph indices
				// search and get CTG font file to embedd
				ctgfile = strings.ToLower(font["ctg"])
				// search and get ctg font file to embedd
				fontfile = getFontFullPath(ctgfile, fontdir)
				if empty_string(fontfile) {
								t.Error("Font file not found: " + ctgfile)
				}
				stream = t._getrawstream(file_get_contents(fontfile))
				out = "<< /Length " + len(stream) + ""
				if Substr(&ParamsSubstr{s: fontfile, start: -2}) == ".z" {
								// check file extension
								// Decompresses data encoded using the public-domain
								// zlib/deflate compression method, reproducing the
								// original text or binary data
								out += " /Filter /FlateDecode"
				}
				out += " >>"
				out += " stream" + "\n" + stream + "\n" + "endstream"
				out += "\n" + "endobj"
				t._out(out)
	}

}

func (t *TCPDF) _putcidfont0(font interface{}) {
		var v interface{}
	var k string
	var longname string
	var cw 
	var uni2cid interface{}
	cidoffset := 0
	if !font["cw"][1] != nil {
				cidoffset = 31
	}

	if font["cidinfo"]["uni2cid"] != nil {
				// convert unicode to cid.
				uni2cid = font["cidinfo"]["uni2cid"]
				cw = []interface{}{
				}
				for uni, width := range font["cw"] {
					if uni2cid[uni] != nil {
										cw[uni2cid[uni] + cidoffset] = width
					} else if uni < 256 {
										cw[uni] = width
					}
					// else unknown character
				}
				font = append(font, map[string]{
					"cw": cw,
				}...)
	}

	name := font["name"]
	enc := font["enc"]
	if enc {
				longname = name + "-" + enc
	} else {
				longname = name
	}

	out := t._getobj(t.font_obj_ids[font["fontkey"]]) + "\n"
	out += "<</Type /Font"
	out += " /Subtype /Type0"
	out += " /BaseFont /" + longname
	out += " /Name /F" + font["i"]
	if enc {
				out += " /Encoding /" + enc
	}

	out += " /DescendantFonts [" + t.n + 1 + " 0 R]"
	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
	oid := t._newobj()
	out = "<</Type /Font"
	out += " /Subtype /CIDFontType0"
	out += " /BaseFont /" + name
	cidinfo := "/Registry " + t._datastring(font["cidinfo"]["Registry"], oid)
	cidinfo += " /Ordering " + t._datastring(font["cidinfo"]["Ordering"], oid)
	cidinfo += " /Supplement " + font["cidinfo"]["Supplement"]
	out += " /CIDSystemInfo <<" + cidinfo + ">>"
	out += " /FontDescriptor " + t.n + 1 + " 0 R"
	out += " /DW " + font["dw"]
	out += "\n" + _putfontwidths(font, cidoffset)
	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
	t._newobj()
	s := "<</Type /FontDescriptor /FontName /" + name
	for k, v := range font["desc"] {
		if k != "Style" {
						if is_float(v) {
											v = fmt.Sprintf("%f", v)
						}
						s += " /" + k + " " + v + ""
		}

	}

	s += ">>"
	s += "\n" + "endobj"
	t._out(s)
}

func (t *TCPDF) _putimages() {
		var stream interface{}
	var i float64
	var count_info interface{}
	var icc bool
	var oid interface{}
	var altoid interface{}
	var info float64
	var pal interface{}
	var maxval float64
	var trns string
	var out string
	filter := ternary(t.compress,"/Filter /FlateDecode ","")
	for _, file := range t.imagekeys {
		info = t.getImageBuffer(file)
		// set object for alternate images array

		altoid = nil
		if !t.pdfa_mode && info["altimgs"] != nil && !Empty(info["altimgs"]) {
						altoid = t._newobj()
						out = "["
						for _, altimage := range info["altimgs"] {
							if t.xobjects["I" + altimage[0]]["n"] != nil {
													out += " << /Image " + t.xobjects["I" + altimage[0]]["n"] + " 0 R"
													out += " /DefaultForPrinting"
													if altimage[1] == true {
																				out += " true"
													} else {
																				out += " false"
													}
													out += " >>"
							}
						}
						out += " ]"
						out += "\n" + "endobj"
						t._out(out)
		}

		// set image object

		oid = t._newobj()
		t.xobjects["I" + info["i"]] = map[string]interface{}{
			"n": oid,
		}
		t.setImageSubBuffer(file, "n", t.n)
		out = "<</Type /XObject"
		out += " /Subtype /Image"
		out += " /Width " + info["w"]
		out += " /Height " + info["h"]
		if array_key_exists("masked", info) {
						out += " /SMask " + t.n - 1 + " 0 R"
		}

		// set color space

		icc = false
		if info["icc"] != nil && info["icc"] != false {
						// ICC Colour Space
						icc = true
						out += " /ColorSpace [/ICCBased " + t.n + 1 + " 0 R]"
		} else if info["cs"] == "Indexed" {
						// Indexed Colour Space
						out += " /ColorSpace [/Indexed /DeviceRGB " + len(info["pal"]) / 3 - 1 + " " + t.n + 1 + " 0 R]"
		} else {
						// Device Colour Space
						out += " /ColorSpace /" + info["cs"]
		}

		if info["cs"] == "DeviceCMYK" {
						out += " /Decode [1 0 1 0 1 0 1 0]"
		}

		out += " /BitsPerComponent " + info["bpc"]
		if altoid > 0 {
						// reference to alternate images dictionary
						out += " /Alternates " + altoid + " 0 R"
		}

		if info["exurl"] != nil && !Empty(info["exurl"]) {
						// external stream
						out += " /Length 0"
						out += " /F << /FS /URL /F " + t._datastring(info["exurl"], oid) + " >>"
						if info["f"] != nil {
											out += " /FFilter /" + info["f"]
						}
						out += " >>"
						out += " stream" + "\n" + "endstream"
		} else {
						if info["f"] != nil {
											out += " /Filter /" + info["f"]
						}
						if info["parms"] != nil {
											out += " " + info["parms"]
						}
						if info["trns"] != nil && IsArray(info["trns"]) {
											trns = ""
											count_info = len(info["trns"])
											if info["cs"] == "Indexed" {
																	maxval = pow(2, info["bpc"]) - 1
																	for i = 0;i < count_info;i++ {
																		if info["trns"][i] != 0 && info["trns"][i] != maxval {
																										// this is not a binary type mask @TODO: create a SMask
																										trns = ""
																										break
																		} else if Empty(trns) && info["trns"][i] == 0 {
																										// store the first fully transparent value
																										trns += i + " " + i + " "
																		}
																	}
											} else {
																	// grayscale or RGB
																	for i = 0;i < count_info;i++ {
																		if info["trns"][i] == 0 {
																										trns += info["trns"][i] + " " + info["trns"][i] + " "
																		}
																	}
											}
											// Colour Key Masking
											if !Empty(trns) {
																	out += " /Mask [" + trns + "]"
											}
						}
						stream = t._getrawstream(info["data"])
						out += " /Length " + len(stream) + " >>"
						out += " stream" + "\n" + stream + "\n" + "endstream"
		}

		out += "\n" + "endobj"
		t._out(out)
		if icc {
						// ICC colour profile
						t._newobj()
						icc = ternary(t.compress,gzcompress(info["icc"]),info["icc"])
						icc = t._getrawstream(icc)
						t._out("<</N " + info["ch"] + " /Alternate /" + info["cs"] + " " + filter + "/Length " + len(icc) + ">> stream" + "\n" + icc + "\n" + "endstream" + "\n" + "endobj")
		} else if info["cs"] == "Indexed" {
						// colour palette
						t._newobj()
						pal = ternary(t.compress,gzcompress(info["pal"]),info["pal"])
						pal = t._getrawstream(pal)
						t._out("<<" + filter + "/Length " + len(pal) + ">> stream" + "\n" + pal + "\n" + "endstream" + "\n" + "endobj")
		}

	}

}

func (t *TCPDF) _putxobjects() {
		var gs string
	var gp string
	var out string
	var stream interface{}
	for key, data := range t.xobjects {
		if data["outdata"] != nil {
						stream = strings.ReplaceAll(strings.TrimSpace(data["outdata"]), t.epsmarker, "")
						out = t._getobj(data["n"]) + "\n"
						out += "<<"
						out += " /Type /XObject"
						out += " /Subtype /Form"
						out += " /FormType 1"
						if t.compress {
											stream = gzcompress(stream)
											out += " /Filter /FlateDecode"
						}
						out += fmt.Sprintf(" /BBox [%f %f %f %f]", data["x"] * t.k, -data["y"] * t.k, data["w"] + data["x"] * t.k, data["h"] - data["y"] * t.k)
						out += " /Matrix [1 0 0 1 0 0]"
						out += " /Resources <<"
						out += " /ProcSet [/PDF /Text /ImageB /ImageC /ImageI]"
						if !t.pdfa_mode || t.pdfa_version >= 2 {
											// transparency
											if data["extgstates"] != nil && !Empty(data["extgstates"]) {
																	out += " /ExtGState <<"
																	for k, extgstate := range data["extgstates"] {
																		if t.extgstates[k]["name"] != nil {
																										out += " /" + t.extgstates[k]["name"]
																		} else {
																										out += " /GS" + k
																		}
																		out += " " + t.extgstates[k]["n"] + " 0 R"
																	}
																	out += " >>"
											}
											if data["gradients"] != nil && !Empty(data["gradients"]) {
																	gp = ""
																	gs = ""
																	for id, grad := range data["gradients"] {
																		// gradient patterns
																		gp += " /p" + id + " " + t.gradients[id]["pattern"] + " 0 R"
																		// gradient shadings
																		gs += " /Sh" + id + " " + t.gradients[id]["id"] + " 0 R"
																	}
																	out += " /Pattern <<" + gp + " >>"
																	out += " /Shading <<" + gs + " >>"
											}
						}
						// spot colors
						if data["spot_colors"] != nil && !Empty(data["spot_colors"]) {
											out += " /ColorSpace <<"
											for name, color := range data["spot_colors"] {
												out += " /CS" + color["i"] + " " + t.spot_colors[name]["n"] + " 0 R"
											}
											out += " >>"
						}
						// fonts
						if !Empty(data["fonts"]) {
											out += " /Font <<"
											for fontkey, fontid := range data["fonts"] {
												out += " /F" + fontid + " " + t.font_obj_ids[fontkey] + " 0 R"
											}
											out += " >>"
						}
						// images or nested xobjects
						if !Empty(data["images"]) || !Empty(data["xobjects"]) {
											out += " /XObject <<"
											for _, imgid := range data["images"] {
												out += " /I" + imgid + " " + t.xobjects["I" + imgid]["n"] + " 0 R"
											}
											for sub_id, sub_objid := range data["xobjects"] {
												out += " /" + sub_id + " " + sub_objid["n"] + " 0 R"
											}
											out += " >>"
						}
						out += " >>"
						// end resources
						if data["group"] != nil && data["group"] != false {
											// set transparency group
											out += " /Group << /Type /Group /S /Transparency"
											if IsArray(data["group"]) {
																	if data["group"]["CS"] != nil && !Empty(data["group"]["CS"]) {
																								out += " /CS /" + data["group"]["CS"]
																	}
																	if data["group"]["I"] != nil {
																								out += " /I /" + ternary(data["group"]["I"] == true,"true","false")
																	}
																	if data["group"]["K"] != nil {
																								out += " /K /" + ternary(data["group"]["K"] == true,"true","false")
																	}
											}
											out += " >>"
						}
						stream = t._getrawstream(stream, data["n"])
						out += " /Length " + len(stream)
						out += " >>"
						out += " stream" + "\n" + stream + "\n" + "endstream"
						out += "\n" + "endobj"
						t._out(out)
		}

	}

}

func (t *TCPDF) _putspotcolors() {
		var out string
	for name, color := range t.spot_colors {
		t._newobj()
		t.spot_colors[name]["n"] = t.n
		out = "[/Separation /" + strings.ReplaceAll(name, " ", "#20")
		out += " /DeviceCMYK <<"
		out += " /Range [0 1 0 1 0 1 0 1] /C0 [0 0 0 0]"
		out += " " + fmt.Sprintf("/C1 [%f %f %f %f] ", color["C"] / 100, color["M"] / 100, color["Y"] / 100, color["K"] / 100)
		out += " /FunctionType 2 /Domain [0 1] /N 1>>]"
		out += "\n" + "endobj"
		t._out(out)
	}

}

func (t *TCPDF) _getxobjectdict() string {
		out := ""
	for id, objid := range t.xobjects {
		out += " /" + id + " " + objid["n"] + " 0 R"
	}

	return out
}

func (t *TCPDF) _putresourcedict() {
		var gs string
	var gp string
	var font interface{}
	out := t._getobj(2) + "\n"
	out += "<< /ProcSet [/PDF /Text /ImageB /ImageC /ImageI]"
	out += " /Font <<"
	for _, fontkey := range t.fontkeys {
		font = t.getFontBuffer(fontkey)
		out += " /F" + font["i"] + " " + font["n"] + " 0 R"
	}

	out += " >>"
	out += " /XObject <<"
	out += t._getxobjectdict()
	out += " >>"
	// layers

	if !Empty(t.pdflayers) {
				out += " /Properties <<"
				for _, layer := range t.pdflayers {
					out += " /" + layer["layer"] + " " + layer["objid"] + " 0 R"
				}
				out += " >>"
	}

	if !t.pdfa_mode || t.pdfa_version >= 2 {
				// transparency
				if t.extgstates != nil && !Empty(t.extgstates) {
								out += " /ExtGState <<"
								for k, extgstate := range t.extgstates {
									if extgstate["name"] != nil {
															out += " /" + extgstate["name"]
									} else {
															out += " /GS" + k
									}
									out += " " + extgstate["n"] + " 0 R"
								}
								out += " >>"
				}
				if t.gradients != nil && !Empty(t.gradients) {
								gp = ""
								gs = ""
								for id, grad := range t.gradients {
									// gradient patterns
									gp += " /p" + id + " " + grad["pattern"] + " 0 R"
									// gradient shadings
									gs += " /Sh" + id + " " + grad["id"] + " 0 R"
								}
								out += " /Pattern <<" + gp + " >>"
								out += " /Shading <<" + gs + " >>"
				}
	}

	// spot colors

	if t.spot_colors != nil && !Empty(t.spot_colors) {
				out += " /ColorSpace <<"
				for _, color := range t.spot_colors {
					out += " /CS" + color["i"] + " " + color["n"] + " 0 R"
				}
				out += " >>"
	}

	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
}

func (t *TCPDF) _putresources() {
		t._putextgstates()
	t._putocg()
	t._putfonts()
	t._putimages()
	t._putspotcolors()
	t._putshaders()
	t._putxobjects()
	t._putresourcedict()
	t._putdests()
	t._putEmbeddedFiles()
	t._putannotsobjs()
	t._putjavascript()
	t._putbookmarks()
	t._putencryption()
}

func (t *TCPDF) _putinfo() float64 {
		oid := t._newobj()
	out := "<<"
	// store current isunicode value

	prev_isunicode := t.isunicode
	if t.docinfounicode {
				t.isunicode = true
	}

	if !empty_string(t.title) {
				// The document's title.
				out += " /Title " + t._textstring(t.title, oid)
	}

	if !empty_string(t.author) {
				// The name of the person who created the document.
				out += " /Author " + t._textstring(t.author, oid)
	}

	if !empty_string(t.subject) {
				// The subject of the document.
				out += " /Subject " + t._textstring(t.subject, oid)
	}

	if !empty_string(t.keywords) {
				// Keywords associated with the document.
				out += " /Keywords " + t._textstring(t.keywords, oid)
	}

	if !empty_string(t.creator) {
				// If the document was converted to PDF from another format, the name of the conforming product that created the original document from which it was converted.
				out += " /Creator " + t._textstring(t.creator, oid)
	}

	// restore previous isunicode value

	t.isunicode = prev_isunicode
	// default producer

	out += " /Producer " + t._textstring(getTCPDFProducer(), oid)
	// The date and time the document was created, in human-readable form

	out += " /CreationDate " + t._datestring(0, t.doc_creation_timestamp)
	// The date and time the document was most recently modified, in human-readable form

	out += " /ModDate " + t._datestring(0, t.doc_modification_timestamp)
	// A name object indicating whether the document has been modified to include trapping information

	out += " /Trapped /False"
	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
	return oid
}

func (t *TCPDF) SetExtraXMP(xmp string) {
		t.custom_xmp = xmp
}

func (t *TCPDF) SetExtraXMPRDF(xmp string) {
		t.custom_xmp_rdf = xmp
}

func (t *TCPDF) _putXMP() float64 {
		oid := t._newobj()
	// store current isunicode value

	prev_isunicode := t.isunicode
	t.isunicode = true
	prev_encrypted := t.encrypted
	t.encrypted = false
	// set XMP data

	xmp := "<?xpacket begin="" + unichr(0xfeff, t.isunicode) + "" id="W5M0MpCehiHzreSzNTczkc9d"?>" + "\n"
	xmp += "<x:xmpmeta xmlns:x="adobe:ns:meta/" x:xmptk="Adobe XMP Core 4.2.1-c043 52.372728, 2009/01/18-15:08:04">" + "\n"
	xmp += "\t" + "<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">" + "\n"
	xmp += "\t\t" + "<rdf:Description rdf:about="" xmlns:dc="http://purl.org/dc/elements/1.1/">" + "\n"
	xmp += "\t\t\t" + "<dc:format>application/pdf</dc:format>" + "\n"
	xmp += "\t\t\t" + "<dc:title>" + "\n"
	xmp += "\t\t\t\t" + "<rdf:Alt>" + "\n"
	xmp += "\t\t\t\t\t" + "<rdf:li xml:lang="x-default">" + _escapeXML(t.title) + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t" + "</rdf:Alt>" + "\n"
	xmp += "\t\t\t" + "</dc:title>" + "\n"
	xmp += "\t\t\t" + "<dc:creator>" + "\n"
	xmp += "\t\t\t\t" + "<rdf:Seq>" + "\n"
	xmp += "\t\t\t\t\t" + "<rdf:li>" + _escapeXML(t.author) + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t" + "</rdf:Seq>" + "\n"
	xmp += "\t\t\t" + "</dc:creator>" + "\n"
	xmp += "\t\t\t" + "<dc:description>" + "\n"
	xmp += "\t\t\t\t" + "<rdf:Alt>" + "\n"
	xmp += "\t\t\t\t\t" + "<rdf:li xml:lang="x-default">" + _escapeXML(t.subject) + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t" + "</rdf:Alt>" + "\n"
	xmp += "\t\t\t" + "</dc:description>" + "\n"
	xmp += "\t\t\t" + "<dc:subject>" + "\n"
	xmp += "\t\t\t\t" + "<rdf:Bag>" + "\n"
	xmp += "\t\t\t\t\t" + "<rdf:li>" + _escapeXML(t.keywords) + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t" + "</rdf:Bag>" + "\n"
	xmp += "\t\t\t" + "</dc:subject>" + "\n"
	xmp += "\t\t" + "</rdf:Description>" + "\n"
	// convert doc creation date format

	dcdate := getFormattedDate(t.doc_creation_timestamp)
	doccreationdate := Substr(&ParamsSubstr{s: dcdate, start: 0, length: 4}) + "-" + Substr(&ParamsSubstr{s: dcdate, start: 4, length: 2}) + "-" + Substr(&ParamsSubstr{s: dcdate, start: 6, length: 2})
	doccreationdate += "T" + Substr(&ParamsSubstr{s: dcdate, start: 8, length: 2}) + ":" + Substr(&ParamsSubstr{s: dcdate, start: 10, length: 2}) + ":" + Substr(&ParamsSubstr{s: dcdate, start: 12, length: 2})
	doccreationdate += Substr(&ParamsSubstr{s: dcdate, start: 14, length: 3}) + ":" + Substr(&ParamsSubstr{s: dcdate, start: 18, length: 2})
	doccreationdate = _escapeXML(doccreationdate)
	// convert doc modification date format

	dmdate := getFormattedDate(t.doc_modification_timestamp)
	docmoddate := Substr(&ParamsSubstr{s: dmdate, start: 0, length: 4}) + "-" + Substr(&ParamsSubstr{s: dmdate, start: 4, length: 2}) + "-" + Substr(&ParamsSubstr{s: dmdate, start: 6, length: 2})
	docmoddate += "T" + Substr(&ParamsSubstr{s: dmdate, start: 8, length: 2}) + ":" + Substr(&ParamsSubstr{s: dmdate, start: 10, length: 2}) + ":" + Substr(&ParamsSubstr{s: dmdate, start: 12, length: 2})
	docmoddate += Substr(&ParamsSubstr{s: dmdate, start: 14, length: 3}) + ":" + Substr(&ParamsSubstr{s: dmdate, start: 18, length: 2})
	docmoddate = _escapeXML(docmoddate)
	xmp += "\t\t" + "<rdf:Description rdf:about="" xmlns:xmp="http://ns.adobe.com/xap/1.0/">" + "\n"
	xmp += "\t\t\t" + "<xmp:CreateDate>" + doccreationdate + "</xmp:CreateDate>" + "\n"
	xmp += "\t\t\t" + "<xmp:CreatorTool>" + t.creator + "</xmp:CreatorTool>" + "\n"
	xmp += "\t\t\t" + "<xmp:ModifyDate>" + docmoddate + "</xmp:ModifyDate>" + "\n"
	xmp += "\t\t\t" + "<xmp:MetadataDate>" + doccreationdate + "</xmp:MetadataDate>" + "\n"
	xmp += "\t\t" + "</rdf:Description>" + "\n"
	xmp += "\t\t" + "<rdf:Description rdf:about="" xmlns:pdf="http://ns.adobe.com/pdf/1.3/">" + "\n"
	xmp += "\t\t\t" + "<pdf:Keywords>" + _escapeXML(t.keywords) + "</pdf:Keywords>" + "\n"
	xmp += "\t\t\t" + "<pdf:Producer>" + _escapeXML(getTCPDFProducer()) + "</pdf:Producer>" + "\n"
	xmp += "\t\t" + "</rdf:Description>" + "\n"
	xmp += "\t\t" + "<rdf:Description rdf:about="" xmlns:xmpMM="http://ns.adobe.com/xap/1.0/mm/">" + "\n"
	uuid := "uuid:" + Substr(&ParamsSubstr{s: t.file_id, start: 0, length: 8}) + "-" + Substr(&ParamsSubstr{s: t.file_id, start: 8, length: 4}) + "-" + Substr(&ParamsSubstr{s: t.file_id, start: 12, length: 4}) + "-" + Substr(&ParamsSubstr{s: t.file_id, start: 16, length: 4}) + "-" + Substr(&ParamsSubstr{s: t.file_id, start: 20, length: 12})
	xmp += "\t\t\t" + "<xmpMM:DocumentID>" + uuid + "</xmpMM:DocumentID>" + "\n"
	xmp += "\t\t\t" + "<xmpMM:InstanceID>" + uuid + "</xmpMM:InstanceID>" + "\n"
	xmp += "\t\t" + "</rdf:Description>" + "\n"
	if t.pdfa_mode {
				xmp += "\t\t" + "<rdf:Description rdf:about="" xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/">" + "\n"
				xmp += "\t\t\t" + "<pdfaid:part>" + t.pdfa_version + "</pdfaid:part>" + "\n"
				xmp += "\t\t\t" + "<pdfaid:conformance>B</pdfaid:conformance>" + "\n"
				xmp += "\t\t" + "</rdf:Description>" + "\n"
	}

	// XMP extension schemas

	xmp += "\t\t" + "<rdf:Description rdf:about="" xmlns:pdfaExtension="http://www.aiim.org/pdfa/ns/extension/" xmlns:pdfaSchema="http://www.aiim.org/pdfa/ns/schema#" xmlns:pdfaProperty="http://www.aiim.org/pdfa/ns/property#">" + "\n"
	xmp += "\t\t\t" + "<pdfaExtension:schemas>" + "\n"
	xmp += "\t\t\t\t" + "<rdf:Bag>" + "\n"
	xmp += "\t\t\t\t\t" + "<rdf:li rdf:parseType="Resource">" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:namespaceURI>http://ns.adobe.com/pdf/1.3/</pdfaSchema:namespaceURI>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:prefix>pdf</pdfaSchema:prefix>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:schema>Adobe PDF Schema</pdfaSchema:schema>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:property>" + "\n"
	xmp += "\t\t\t\t\t\t\t" + "<rdf:Seq>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "<rdf:li rdf:parseType="Resource">" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:category>internal</pdfaProperty:category>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:description>Adobe PDF Schema</pdfaProperty:description>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:name>InstanceID</pdfaProperty:name>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:valueType>URI</pdfaProperty:valueType>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t\t\t\t" + "</rdf:Seq>" + "\n"
	xmp += "\t\t\t\t\t\t" + "</pdfaSchema:property>" + "\n"
	xmp += "\t\t\t\t\t" + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t\t" + "<rdf:li rdf:parseType="Resource">" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:namespaceURI>http://ns.adobe.com/xap/1.0/mm/</pdfaSchema:namespaceURI>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:prefix>xmpMM</pdfaSchema:prefix>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:schema>XMP Media Management Schema</pdfaSchema:schema>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:property>" + "\n"
	xmp += "\t\t\t\t\t\t\t" + "<rdf:Seq>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "<rdf:li rdf:parseType="Resource">" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:category>internal</pdfaProperty:category>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:description>UUID based identifier for specific incarnation of a document</pdfaProperty:description>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:name>InstanceID</pdfaProperty:name>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:valueType>URI</pdfaProperty:valueType>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t\t\t\t" + "</rdf:Seq>" + "\n"
	xmp += "\t\t\t\t\t\t" + "</pdfaSchema:property>" + "\n"
	xmp += "\t\t\t\t\t" + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t\t" + "<rdf:li rdf:parseType="Resource">" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:namespaceURI>http://www.aiim.org/pdfa/ns/id/</pdfaSchema:namespaceURI>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:prefix>pdfaid</pdfaSchema:prefix>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:schema>PDF/A ID Schema</pdfaSchema:schema>" + "\n"
	xmp += "\t\t\t\t\t\t" + "<pdfaSchema:property>" + "\n"
	xmp += "\t\t\t\t\t\t\t" + "<rdf:Seq>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "<rdf:li rdf:parseType="Resource">" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:category>internal</pdfaProperty:category>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:description>Part of PDF/A standard</pdfaProperty:description>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:name>part</pdfaProperty:name>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:valueType>Integer</pdfaProperty:valueType>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "<rdf:li rdf:parseType="Resource">" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:category>internal</pdfaProperty:category>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:description>Amendment of PDF/A standard</pdfaProperty:description>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:name>amd</pdfaProperty:name>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:valueType>Text</pdfaProperty:valueType>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "<rdf:li rdf:parseType="Resource">" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:category>internal</pdfaProperty:category>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:description>Conformance level of PDF/A standard</pdfaProperty:description>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:name>conformance</pdfaProperty:name>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t\t" + "<pdfaProperty:valueType>Text</pdfaProperty:valueType>" + "\n"
	xmp += "\t\t\t\t\t\t\t\t" + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t\t\t\t" + "</rdf:Seq>" + "\n"
	xmp += "\t\t\t\t\t\t" + "</pdfaSchema:property>" + "\n"
	xmp += "\t\t\t\t\t" + "</rdf:li>" + "\n"
	xmp += "\t\t\t\t" + "</rdf:Bag>" + "\n"
	xmp += "\t\t\t" + "</pdfaExtension:schemas>" + "\n"
	xmp += "\t\t" + "</rdf:Description>" + "\n"
	xmp += t.custom_xmp_rdf
	xmp += "\t" + "</rdf:RDF>" + "\n"
	xmp += t.custom_xmp
	xmp += "</x:xmpmeta>" + "\n"
	xmp += "<?xpacket end="w"?>"
	out := "<< /Type /Metadata /Subtype /XML /Length " + len(xmp) + " >> stream" + "\n" + xmp + "\n" + "endstream" + "\n" + "endobj"
	// restore previous isunicode value

	t.isunicode = prev_isunicode
	t.encrypted = prev_encrypted
	t._out(out)
	return oid
}

func (t *TCPDF) _putcatalog() float64 {
		var objrefs string
	var layer_obj_ref string
	var lyrobjs string
	var iccobj interface{}
	var lyrobjs_lock string
	var lyrobjs_off string
	var filter string
	var icc interface{}
	var font interface{}
	// put XMP

	xmpobj := t._putXMP()
	// if required, add standard sRGB ICC colour profile

	if t.pdfa_mode || t.force_srgb {
				iccobj = t._newobj()
				icc = file_get_contents(dirname(__FILE__) + "/include/sRGB.icc")
				filter = ""
				if t.compress {
								filter = " /Filter /FlateDecode"
								icc = gzcompress(icc)
				}
				icc = t._getrawstream(icc)
				t._out("<</N 3 " + filter + "/Length " + len(icc) + ">> stream" + "\n" + icc + "\n" + "endstream" + "\n" + "endobj")
	}

	// start catalog

	oid := t._newobj()
	out := "<< /Type /Catalog"
	out += " /Version /" + t.pDFVersion
	// $out .= ' /Extensions <<>>';

	out += " /Pages 1 0 R"
	// $out .= ' /PageLabels '

	// ...;

	out += " /Names <<"
	if !t.pdfa_mode && !Empty(t.n_js) {
				out += " /JavaScript " + t.n_js
	}

	if !Empty(t.efnames) {
				out += " /EmbeddedFiles <</Names ["
				for fn, fref := range t.efnames {
					out += " " + t._datastring(fn) + " " + fref
				}
				out += " ]>>"
	}

	out += " >>"
	if !Empty(t.dests) {
				out += " /Dests " + t.n_dests + " 0 R"
	}

	out += t._putviewerpreferences()
	if t.layoutMode != nil && !empty_string(t.layoutMode) {
				out += " /PageLayout /" + t.layoutMode
	}

	if t.pageMode != nil && !empty_string(t.pageMode) {
				out += " /PageMode /" + t.pageMode
	}

	if len(t.outlines) > 0 {
				out += " /Outlines " + t.outlineRoot + " 0 R"
				out += " /PageMode /UseOutlines"
	}

	// $out .= ' /Threads []';

	if t.zoomMode == "fullpage" {
				out += " /OpenAction [" + t.page_obj_id[1] + " 0 R /Fit]"
	} else if t.zoomMode == "fullwidth" {
				out += " /OpenAction [" + t.page_obj_id[1] + " 0 R /FitH null]"
	} else if t.zoomMode == "real" {
				out += " /OpenAction [" + t.page_obj_id[1] + " 0 R /XYZ null null 1]"
	} else if !is_string(t.zoomMode) {
				out += fmt.Sprintf(" /OpenAction [" + t.page_obj_id[1] + " 0 R /XYZ null null %f]", t.zoomMode / 100)
	}

	// $out .= ' /AA <<>>';

	// $out .= ' /URI <<>>';

	out += " /Metadata " + xmpobj + " 0 R"
	// $out .= ' /StructTreeRoot <<>>';

	// $out .= ' /MarkInfo <<>>';

	if t.l["a_meta_language"] != nil {
				out += " /Lang " + t._textstring(t.l["a_meta_language"], oid)
	}

	// $out .= ' /SpiderInfo <<>>';

	// set OutputIntent to sRGB IEC61966-2.1 if required

	if t.pdfa_mode || t.force_srgb {
				out += " /OutputIntents [<<"
				out += " /Type /OutputIntent"
				out += " /S /GTS_PDFA1"
				out += " /OutputCondition " + t._textstring("sRGB IEC61966-2.1", oid)
				out += " /OutputConditionIdentifier " + t._textstring("sRGB IEC61966-2.1", oid)
				out += " /RegistryName " + t._textstring("http://www.color.org", oid)
				out += " /Info " + t._textstring("sRGB IEC61966-2.1", oid)
				out += " /DestOutputProfile " + iccobj + " 0 R"
				out += " >>]"
	}

	// $out .= ' /PieceInfo <<>>';

	if !Empty(t.pdflayers) {
				lyrobjs = ""
				lyrobjs_off = ""
				lyrobjs_lock = ""
				for _, layer := range t.pdflayers {
					layer_obj_ref = " " + layer["objid"] + " 0 R"
					lyrobjs += layer_obj_ref
					if layer["view"] == false {
										lyrobjs_off += layer_obj_ref
					}
					if layer["lock"] {
										lyrobjs_lock += layer_obj_ref
					}
				}
				out += " /OCProperties << /OCGs [" + lyrobjs + "]"
				out += " /D <<"
				out += " /Name " + t._textstring("Layers", oid)
				out += " /Creator " + t._textstring("TCPDF", oid)
				out += " /BaseState /ON"
				out += " /OFF [" + lyrobjs_off + "]"
				out += " /Locked [" + lyrobjs_lock + "]"
				out += " /Intent /View"
				out += " /AS ["
				out += " << /Event /Print /OCGs [" + lyrobjs + "] /Category [/Print] >>"
				out += " << /Event /View /OCGs [" + lyrobjs + "] /Category [/View] >>"
				out += " ]"
				out += " /Order [" + lyrobjs + "]"
				out += " /ListMode /AllPages"
				// $out .= ' /RBGroups ['..']';
				// $out .= ' /Locked ['..']';
				out += " >>"
				out += " >>"
	}

	// AcroForm

	if !Empty(t.form_obj_id) || t.sign && t.signature_data["cert_type"] != nil || !Empty(t.empty_signature_appearance) {
				out += " /AcroForm <<"
				objrefs = ""
				if t.sign && t.signature_data["cert_type"] != nil {
								// set reference for signature object
								objrefs += t.sig_obj_id + " 0 R"
				}
				if !Empty(t.empty_signature_appearance) {
								for _, esa := range t.empty_signature_appearance {
									// set reference for empty signature objects
									objrefs += " " + esa["objid"] + " 0 R"
								}
				}
				if !Empty(t.form_obj_id) {
								for _, objid := range t.form_obj_id {
									objrefs += " " + objid + " 0 R"
								}
				}
				out += " /Fields [" + objrefs + "]"
				// It's better to turn off this value and set the appearance stream for each annotation (/AP) to avoid conflicts with signature fields.
				if Empty(t.signature_data["approval"]) || t.signature_data["approval"] != "A" {
								out += " /NeedAppearances false"
				}
				if t.sign && t.signature_data["cert_type"] != nil {
								if t.signature_data["cert_type"] > 0 {
													out += " /SigFlags 3"
								} else {
													out += " /SigFlags 1"
								}
				}
				// $out .= ' /CO ';
				if t.annotation_fonts != nil && !Empty(t.annotation_fonts) {
								out += " /DR <<"
								out += " /Font <<"
								for fontkey, fontid := range t.annotation_fonts {
									out += " /F" + fontid + " " + t.font_obj_ids[fontkey] + " 0 R"
								}
								out += " >> >>"
				}
				font = t.getFontBuffer(ternary(t.pdfa_mode,"pdfa","") + "helvetica")
				out += " /DA " + t._datastring("/F" + font["i"] + " 0 Tf 0 g")
				out += " /Q " + ternary(t.rtl,"2","0")
				// $out .= ' /XFA ';
				out += " >>"
				// signatures
				if t.sign && t.signature_data["cert_type"] != nil && Empty(t.signature_data["approval"]) || t.signature_data["approval"] != "A" {
								if t.signature_data["cert_type"] > 0 {
													out += " /Perms << /DocMDP " + t.sig_obj_id + 1 + " 0 R >>"
								} else {
													out += " /Perms << /UR3 " + t.sig_obj_id + 1 + " 0 R >>"
								}
				}
	}

	// $out .= ' /Legal <<>>';

	// $out .= ' /Requirements []';

	// $out .= ' /Collection <<>>';

	// $out .= ' /NeedsRendering true';

	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
	return oid
}

func (t *TCPDF) _putviewerpreferences() string {
		var PrintPageRangeNum string
	vp := t.viewer_preferences
	out := " /ViewerPreferences <<"
	if t.rtl {
				out += " /Direction /R2L"
	} else {
				out += " /Direction /L2R"
	}

	if vp["HideToolbar"] != nil && vp["HideToolbar"] {
				out += " /HideToolbar true"
	}

	if vp["HideMenubar"] != nil && vp["HideMenubar"] {
				out += " /HideMenubar true"
	}

	if vp["HideWindowUI"] != nil && vp["HideWindowUI"] {
				out += " /HideWindowUI true"
	}

	if vp["FitWindow"] != nil && vp["FitWindow"] {
				out += " /FitWindow true"
	}

	if vp["CenterWindow"] != nil && vp["CenterWindow"] {
				out += " /CenterWindow true"
	}

	if vp["DisplayDocTitle"] != nil && vp["DisplayDocTitle"] {
				out += " /DisplayDocTitle true"
	}

	if vp["NonFullScreenPageMode"] != nil {
				out += " /NonFullScreenPageMode /" + vp["NonFullScreenPageMode"]
	}

	if vp["ViewArea"] != nil {
				out += " /ViewArea /" + vp["ViewArea"]
	}

	if vp["ViewClip"] != nil {
				out += " /ViewClip /" + vp["ViewClip"]
	}

	if vp["PrintArea"] != nil {
				out += " /PrintArea /" + vp["PrintArea"]
	}

	if vp["PrintClip"] != nil {
				out += " /PrintClip /" + vp["PrintClip"]
	}

	if vp["PrintScaling"] != nil {
				out += " /PrintScaling /" + vp["PrintScaling"]
	}

	if vp["Duplex"] != nil && !empty_string(vp["Duplex"]) {
				out += " /Duplex /" + vp["Duplex"]
	}

	if vp["PickTrayByPDFSize"] != nil {
				if vp["PickTrayByPDFSize"] {
								out += " /PickTrayByPDFSize true"
				} else {
								out += " /PickTrayByPDFSize false"
				}
	}

	if vp["PrintPageRange"] != nil {
				PrintPageRangeNum = ""
				for k, v := range vp["PrintPageRange"] {
					PrintPageRangeNum += " " + v - 1 + ""
				}
				out += " /PrintPageRange [" + Substr(&ParamsSubstr{s: PrintPageRangeNum, start: 1}) + "]"
	}

	if vp["NumCopies"] != nil {
				out += " /NumCopies " + IntVal(vp["NumCopies"])
	}

	out += " >>"
	return out
}

func (t *TCPDF) _putheader() {
		t._out("%PDF-" + t.pDFVersion)
	t._out("%" + Chr(0xe2) + Chr(0xe3) + Chr(0xcf) + Chr(0xd3))
}

func (t *TCPDF) _enddoc() {
		var signame interface{}
	var out string
	if t.currentFont["fontkey"] != nil && t.currentFont["subsetchars"] != nil {
				// save subset chars of the previous font
				t.setFontSubBuffer(t.currentFont["fontkey"], "subsetchars", t.currentFont["subsetchars"])
	}

	t.state = 1
	t._putheader()
	t._putpages()
	t._putresources()
	// empty signature fields

	if !Empty(t.empty_signature_appearance) {
				for key, esa := range t.empty_signature_appearance {
					// widget annotation for empty signature
					out = t._getobj(esa["objid"]) + "\n"
					out += "<< /Type /Annot"
					out += " /Subtype /Widget"
					out += " /Rect [" + esa["rect"] + "]"
					out += " /P " + t.page_obj_id[esa["page"]] + " 0 R"
					// link to signature appearance page
					out += " /F 4"
					out += " /FT /Sig"
					signame = esa["name"] + fmt.Sprintf(" [%03d]", key + 1)
					out += " /T " + t._textstring(signame, esa["objid"])
					out += " /Ff 0"
					out += " >>"
					out += "\n" + "endobj"
					t._out(out)
				}
	}

	// Signature

	if t.sign && t.signature_data["cert_type"] != nil {
				// widget annotation for signature
				out = t._getobj(t.sig_obj_id) + "\n"
				out += "<< /Type /Annot"
				out += " /Subtype /Widget"
				out += " /Rect [" + t.signature_appearance["rect"] + "]"
				out += " /P " + t.page_obj_id[t.signature_appearance["page"]] + " 0 R"
				// link to signature appearance page
				out += " /F 4"
				out += " /FT /Sig"
				out += " /T " + t._textstring(t.signature_appearance["name"], t.sig_obj_id)
				out += " /Ff 0"
				out += " /V " + t.sig_obj_id + 1 + " 0 R"
				out += " >>"
				out += "\n" + "endobj"
				t._out(out)
				// signature
				t._putsignature()
	}

	// Info

	objid_info := t._putinfo()
	// Catalog

	objid_catalog := t._putcatalog()
	// Cross-ref

	o := t.bufferlen
	// XREF section

	t._out("xref")
	t._out("0 " + t.n + 1)
	t._out("0000000000 65535 f ")
	freegen := t.n + 2
	for i := 1;i <= t.n;i++ {
		if !t.offsets[i] != nil && i > 1 {
						t._out(fmt.Sprintf("0000000000 %05d f ", freegen))
						freegen++
		} else {
						t._out(fmt.Sprintf("%010d 00000 n ", t.offsets[i]))
		}

	}
	// TRAILER

	out = "trailer" + "\n"
	out += "<<"
	out += " /Size " + t.n + 1
	out += " /Root " + objid_catalog + " 0 R"
	out += " /Info " + objid_info + " 0 R"
	if t.encrypted {
				out += " /Encrypt " + t.encryptdata["objid"] + " 0 R"
	}

	out += " /ID [ <" + t.file_id + "> <" + t.file_id + "> ]"
	out += " >>"
	t._out(out)
	t._out("startxref")
	t._out(o)
	t._out("%%EOF")
	t.state = 3
	// end-of-doc

}

func (t *TCPDF) _beginpage(orientation string, format interface{}) {
		orientation = ""
	format = ""
	t.page++
	t.pageobjects[t.page] = []interface{}{
	}
	t.setPageBuffer(t.page, "")
	// initialize array for graphics tranformation positions inside a page buffer

	t.transfmrk[t.page] = []interface{}{
	}
	t.state = 2
	if empty_string(orientation) {
				if t.curOrientation != nil {
								orientation = t.curOrientation
				} else if t.fwPt > t.fhPt {
								// landscape
								orientation = "L"
				} else {
								// portrait
								orientation = "P"
				}
	}

	if empty_string(format) {
				t.pagedim[t.page] = t.pagedim[t.page - 1]
				t.SetPageOrientation(orientation)
	} else {
				t.setPageFormat(format, orientation)
	}

	if t.rtl {
				t.x = t.w - t.rMargin
	} else {
				t.x = t.lMargin
	}

	t.y = t.tMargin
	if t.newpagegroup[t.page] != nil {
				// start a new group
				t.currpagegroup = t.newpagegroup[t.page]
				t.pagegroups[t.currpagegroup] = 1
	} else if t.currpagegroup != nil && t.currpagegroup > 0 {
				t.pagegroups[t.currpagegroup]++
	}

}

func (t *TCPDF) _endpage() {
		t.SetVisibility("all")
	t.state = 1
}

func (t *TCPDF) _newobj() float64 {
		t._out(t._getobj())
	return t.n
}

func (t *TCPDF) _getobj(objid float64) string {
		objid = null
	if empty_string(objid) {
				t.n++
				objid = t.n
	}

	t.offsets[objid] = t.bufferlen
	t.pageobjects[t.page] = append(t.pageobjects[t.page], objid...)
	return objid + " 0 obj"
}

func (t *TCPDF) _dounderline(x float64, y float64, txt string) {
		w := t.GetStringWidth(txt)
	return t._dounderlinew(x, y, w)
}

func (t *TCPDF) _dounderlinew(x float64, y float64, w float64) {
		linew := -t.currentFont["ut"] / 1000 * t.fontSizePt
	return fmt.Sprintf("%f %f %f %f re f", x * t.k, t.h - y * t.k + linew, w * t.k, linew)
}

func (t *TCPDF) _dolinethrough(x float64, y float64, txt string) {
		w := t.GetStringWidth(txt)
	return t._dolinethroughw(x, y, w)
}

func (t *TCPDF) _dolinethroughw(x float64, y float64, w float64) {
		linew := -t.currentFont["ut"] / 1000 * t.fontSizePt
	return fmt.Sprintf("%f %f %f %f re f", x * t.k, t.h - y * t.k + linew + t.fontSizePt / 3, w * t.k, linew)
}

func (t *TCPDF) _dooverline(x float64, y float64, txt string) {
		w := t.GetStringWidth(txt)
	return t._dooverlinew(x, y, w)
}

func (t *TCPDF) _dooverlinew(x float64, y float64, w float64) {
		linew := -t.currentFont["ut"] / 1000 * t.fontSizePt
	return fmt.Sprintf("%f %f %f %f re f", x * t.k, t.h - y + t.fontAscent * t.k - linew, w * t.k, linew)
}

func (t *TCPDF) _datastring(s string, n float64) string {
		n = 0
	if n == 0 {
				n = t.n
	}

	s = t._encrypt_data(n, s)
	return "(" + _escape(s) + ")"
}

func (t *TCPDF) SetDocCreationTimestamp(time interface{}) {
		if is_string(time) {
				time = getTimestamp(time)
	}

	t.doc_creation_timestamp = IntVal(time)
}

func (t *TCPDF) SetDocModificationTimestamp(time interface{}) {
		if is_string(time) {
				time = getTimestamp(time)
	}

	t.doc_modification_timestamp = IntVal(time)
}

func (t *TCPDF) GetDocCreationTimestamp() float64 {
		return t.doc_creation_timestamp
}

func (t *TCPDF) GetDocModificationTimestamp() float64 {
		return t.doc_modification_timestamp
}

func (t *TCPDF) _datestring(n float64, timestamp float64) string {
		n = 0
	timestamp = 0
	if Empty(timestamp) || timestamp < 0 {
				timestamp = t.doc_creation_timestamp
	}

	return t._datastring("D:" + getFormattedDate(timestamp), n)
}

func (t *TCPDF) _textstring(s string, n float64) string {
		n = 0
	if t.isunicode {
				// Convert string to UTF-16BE
				s = UTF8ToUTF16BE(s, true, t.isunicode, t.currentFont)
	}

	return t._datastring(s, n)
}

func (t *TCPDF) _getrawstream(s string, n float64) {
		n = 0
	if n <= 0 {
				// default to current object
				n = t.n
	}

	return t._encrypt_data(n, s)
}

func (t *TCPDF) _out(s string) {
		var footer interface{}
	var page interface{}
	var pagebuff interface{}
	if t.state == 2 {
				if t.inxobj {
								// we are inside an XObject template
								t.xobjects[t.xobjid]["outdata"] += s + "\n"
				} else if !t.inFooter && t.footerlen[t.page] != nil && t.footerlen[t.page] > 0 {
								// puts data before page footer
								pagebuff = t.getPageBuffer(t.page)
								page = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: -t.footerlen[t.page]})
								footer = Substr(&ParamsSubstr{s: pagebuff, start: -t.footerlen[t.page]})
								t.setPageBuffer(t.page, page + s + "\n" + footer)
								// update footer position
								t.footerpos[t.page] += len(s + "\n")
				} else {
								// set page data
								t.setPageBuffer(t.page, s + "\n", true)
				}
	} else if t.state > 0 {
				// set general data
				t.setBuffer(s + "\n")
	}

}

func (t *TCPDF) SetHeaderFont(font map[int]interface{}) {
		t.header_font = font
}

func (t *TCPDF) GetHeaderFont() map[int]interface{} {
		return t.header_font
}

func (t *TCPDF) SetFooterFont(font map[int]interface{}) {
		t.footer_font = font
}

func (t *TCPDF) GetFooterFont() map[int]interface{} {
		return t.footer_font
}

func (t *TCPDF) SetLanguageArray(language interface{}) {
		t.l = language
	if t.l["a_meta_dir"] != nil {
				t.rtl = ternary(t.l["a_meta_dir"] == "rtl",true,false)
	} else {
				t.rtl = false
	}

}

func (t *TCPDF) GetPDFData() {
		if t.state < 3 {
				t.Close()
	}

	return t.buffer
}

func (t *TCPDF) AddHtmlLink(url string, name string, fill bool, firstline bool, color interface{}, style string, firstblock bool) float64 {
		var lnky float64
	var page interface{}
	var lnkdata interface{}
	fill = false
	firstline = false
	color = null
	style = -1
	firstblock = false
	if url[1] != nil && url[0] == "#" && is_numeric(url[1]) {
				// convert url to internal link
				lnkdata = strings.Split(",", url)
				if lnkdata[0] != nil {
								page = Substr(&ParamsSubstr{s: lnkdata[0], start: 1})
								if lnkdata[1] != nil && len(lnkdata[1]) > 0 {
													lnky = FloatVal(lnkdata[1])
								} else {
													lnky = 0
								}
								url = t.AddLink()
								t.SetLink(url, lnky, page)
				}
	}

	// store current settings

	prevcolor := t.fgcolor
	prevstyle := t.fontStyle
	if Empty(color) {
				t.SetTextColorArray(t.htmlLinkColorArray)
	} else {
				t.SetTextColorArray(color)
	}

	if style == -1 {
				t.SetFont("", t.fontStyle + t.htmlLinkFontStyle)
	} else {
				t.SetFont("", t.fontStyle + style)
	}

	ret := t.Write(t.lasth, name, url, fill, "", false, 0, firstline, firstblock, 0)
	// restore settings

	t.SetFont("", prevstyle)
	t.SetTextColorArray(prevcolor)
	return ret
}

func (t *TCPDF) PixelsToUnits(px float64) float64 {
		return px / t.imgscale * t.k
}

func (t *TCPDF) Unhtmlentities(text_to_convert string) string {
		return html_entity_decode(text_to_convert, ENT_QUOTES, t.encoding)
}

func (t *TCPDF) _objectkey(n float64) float64 {
		objkey := append(t.encryptdata["key"], pack("VXxx", n))
	if t.encryptdata["mode"] == 2 {
				// AES-128
				// AES padding
				objkey += "\x73\x41\x6C\x54"
				// sAlT
	}

	objkey = Substr(&ParamsSubstr{s: _md5_16(objkey), start: 0, length: t.encryptdata["Length"] / 8 + 5})
	objkey = Substr(&ParamsSubstr{s: objkey, start: 0, length: 16})
	return objkey
}

func (t *TCPDF) _encrypt_data(n float64, s string) string {
		if !t.encrypted {
				return s
	}

	switch t.encryptdata["mode"] {
	case 0:
		// RC4-40

	case 1:
		{
		// RC4-128

		s = _RC4(t._objectkey(n), s, t.last_enc_key, t.last_enc_key_c)
		break
		}
	case 2:
		{
		// AES-128

		s = _AES(t._objectkey(n), s)
		break
		}
	case 3:
		{
		// AES-256

		s = _AES(t.encryptdata["key"], s)
		break
		}
	}

	return s
}

func (t *TCPDF) _putencryption() {
		if !t.encrypted {
				return
	}

	t.encryptdata["objid"] = t._newobj()
	out := "<<"
	if !t.encryptdata["Filter"] != nil || Empty(t.encryptdata["Filter"]) {
				t.encryptdata["Filter"] = "Standard"
	}

	out += " /Filter /" + t.encryptdata["Filter"]
	if t.encryptdata["SubFilter"] != nil && !Empty(t.encryptdata["SubFilter"]) {
				out += " /SubFilter /" + t.encryptdata["SubFilter"]
	}

	if !t.encryptdata["V"] != nil || Empty(t.encryptdata["V"]) {
				t.encryptdata["V"] = 1
	}

	// V is a code specifying the algorithm to be used in encrypting and decrypting the document

	out += " /V " + t.encryptdata["V"]
	if t.encryptdata["Length"] != nil && !Empty(t.encryptdata["Length"]) {
				// The length of the encryption key, in bits. The value shall be a multiple of 8, in the range 40 to 256
				out += " /Length " + t.encryptdata["Length"]
	} else {
				out += " /Length 40"
	}

	if t.encryptdata["V"] >= 4 {
				if !t.encryptdata["StmF"] != nil || Empty(t.encryptdata["StmF"]) {
								t.encryptdata["StmF"] = "Identity"
				}
				if !t.encryptdata["StrF"] != nil || Empty(t.encryptdata["StrF"]) {
								// The name of the crypt filter that shall be used when decrypting all strings in the document.
								t.encryptdata["StrF"] = "Identity"
				}
				// A dictionary whose keys shall be crypt filter names and whose values shall be the corresponding crypt filter dictionaries.
				if t.encryptdata["CF"] != nil && !Empty(t.encryptdata["CF"]) {
								out += " /CF <<"
								out += " /" + t.encryptdata["StmF"] + " <<"
								out += " /Type /CryptFilter"
								if t.encryptdata["CF"]["CFM"] != nil && !Empty(t.encryptdata["CF"]["CFM"]) {
													// The method used
													out += " /CFM /" + t.encryptdata["CF"]["CFM"]
													if t.encryptdata["pubkey"] {
																			out += " /Recipients ["
																			for _, rec := range t.encryptdata["Recipients"] {
																				out += " <" + rec + ">"
																			}
																			out += " ]"
																			if t.encryptdata["CF"]["EncryptMetadata"] != nil && !t.encryptdata["CF"]["EncryptMetadata"] {
																										out += " /EncryptMetadata false"
																			} else {
																										out += " /EncryptMetadata true"
																			}
													}
								} else {
													out += " /CFM /None"
								}
								if t.encryptdata["CF"]["AuthEvent"] != nil && !Empty(t.encryptdata["CF"]["AuthEvent"]) {
													// The event to be used to trigger the authorization that is required to access encryption keys used by this filter.
													out += " /AuthEvent /" + t.encryptdata["CF"]["AuthEvent"]
								} else {
													out += " /AuthEvent /DocOpen"
								}
								if t.encryptdata["CF"]["Length"] != nil && !Empty(t.encryptdata["CF"]["Length"]) {
													// The bit length of the encryption key.
													out += " /Length " + t.encryptdata["CF"]["Length"]
								}
								out += " >> >>"
				}
				// The name of the crypt filter that shall be used by default when decrypting streams.
				out += " /StmF /" + t.encryptdata["StmF"]
				// The name of the crypt filter that shall be used when decrypting all strings in the document.
				out += " /StrF /" + t.encryptdata["StrF"]
				if t.encryptdata["EFF"] != nil && !Empty(t.encryptdata["EFF"]) {
								// The name of the crypt filter that shall be used when encrypting embedded file streams that do not have their own crypt filter specifier.
								out += " /EFF /" + t.encryptdata[""]
				}
	}

	// Additional encryption dictionary entries for the standard security handler

	if t.encryptdata["pubkey"] {
				if t.encryptdata["V"] < 4 && t.encryptdata["Recipients"] != nil && !Empty(t.encryptdata["Recipients"]) {
								out += " /Recipients ["
								for _, rec := range t.encryptdata["Recipients"] {
									out += " <" + rec + ">"
								}
								out += " ]"
				}
	} else {
				out += " /R"
				if t.encryptdata["V"] == 5 {
								// AES-256
								out += " 5"
								out += " /OE (" + _escape(t.encryptdata["OE"]) + ")"
								out += " /UE (" + _escape(t.encryptdata["UE"]) + ")"
								out += " /Perms (" + _escape(t.encryptdata["perms"]) + ")"
				} else if t.encryptdata["V"] == 4 {
								// AES-128
								out += " 4"
				} else if t.encryptdata["V"] < 2 {
								// RC-40
								out += " 2"
				} else {
								// RC-128
								out += " 3"
				}
				out += " /O (" + _escape(t.encryptdata["O"]) + ")"
				out += " /U (" + _escape(t.encryptdata["U"]) + ")"
				out += " /P " + t.encryptdata["P"]
				if t.encryptdata["EncryptMetadata"] != nil && !t.encryptdata["EncryptMetadata"] {
								out += " /EncryptMetadata false"
				} else {
								out += " /EncryptMetadata true"
				}
	}

	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
}

func (t *TCPDF) _Uvalue() string {
		var seed interface{}
	var j float64
	var ek string
	var i float64
	var len interface{}
	var enc interface{}
	var tmp interface{}
	if t.encryptdata["mode"] == 0 {
				// RC4-40
				return _RC4(t.encryptdata["key"], enc_padding, t.last_enc_key, t.last_enc_key_c)
	} else if t.encryptdata["mode"] < 3 {
				// RC4-128, AES-128
				tmp = _md5_16(enc_padding + t.encryptdata["fileid"])
				enc = _RC4(t.encryptdata["key"], tmp, t.last_enc_key, t.last_enc_key_c)
				len = len(tmp)
				for i = 1;i <= 19;i++ {
					ek = ""
					for j = 0;j < len;j++ {
						ek += Chr(ord(t.encryptdata["key"][j]))
					}
					enc = _RC4(ek, enc, t.last_enc_key, t.last_enc_key_c)
				}
				enc += str_repeat("\x00", 16)
				return Substr(&ParamsSubstr{s: enc, start: 0, length: 32})
	} else if t.encryptdata["mode"] == 3 {
				// AES-256
				seed = _md5_16(getRandomSeed())
				// User Validation Salt
				t.encryptdata["UVS"] = Substr(&ParamsSubstr{s: seed, start: 0, length: 8})
				// User Key Salt
				t.encryptdata["UKS"] = Substr(&ParamsSubstr{s: seed, start: 8, length: 16})
				return hash("sha256", t.encryptdata["user_password"] + t.encryptdata["UVS"], true) + t.encryptdata["UVS"] + t.encryptdata["UKS"]
	}

}

func (t *TCPDF) _UEvalue() string {
		hashkey := hash("sha256", t.encryptdata["user_password"] + t.encryptdata["UKS"], true)
	return _AESnopad(hashkey, t.encryptdata["key"])
}

func (t *TCPDF) _Ovalue() string {
		var enc interface{}
	var owner_key interface{}
	var i float64
	var tmp interface{}
	var seed interface{}
	var j float64
	var ek string
	var len interface{}
	if t.encryptdata["mode"] < 3 {
				// RC4-40, RC4-128, AES-128
				tmp = _md5_16(t.encryptdata["owner_password"])
				if t.encryptdata["mode"] > 0 {
								for i = 0;i < 50;i++ {
									tmp = _md5_16(tmp)
								}
				}
				owner_key = Substr(&ParamsSubstr{s: tmp, start: 0, length: t.encryptdata["Length"] / 8})
				enc = _RC4(owner_key, t.encryptdata["user_password"], t.last_enc_key, t.last_enc_key_c)
				if t.encryptdata["mode"] > 0 {
								len = len(owner_key)
								for i = 1;i <= 19;i++ {
									ek = ""
									for j = 0;j < len;j++ {
										ek += Chr(ord(owner_key[j]))
									}
									enc = _RC4(ek, enc, t.last_enc_key, t.last_enc_key_c)
								}
				}
				return enc
	} else if t.encryptdata["mode"] == 3 {
				// AES-256
				seed = _md5_16(getRandomSeed())
				// Owner Validation Salt
				t.encryptdata["OVS"] = Substr(&ParamsSubstr{s: seed, start: 0, length: 8})
				// Owner Key Salt
				t.encryptdata["OKS"] = Substr(&ParamsSubstr{s: seed, start: 8, length: 16})
				return hash("sha256", t.encryptdata["owner_password"] + t.encryptdata["OVS"] + t.encryptdata["U"], true) + t.encryptdata["OVS"] + t.encryptdata["OKS"]
	}

}

func (t *TCPDF) _OEvalue() string {
		hashkey := hash("sha256", t.encryptdata["owner_password"] + t.encryptdata["OKS"] + t.encryptdata["U"], true)
	return _AESnopad(hashkey, t.encryptdata["key"])
}

func (t *TCPDF) _fixAES256Password(password string) string {
		psw := ""
	// password to be returned

	psw_array := utf8Bidi(UTF8StringToArray(password, t.isunicode, t.currentFont), password, t.rtl, t.isunicode, t.currentFont)
	for _, c := range psw_array {
		psw += unichr(c, t.isunicode)
	}

	return Substr(&ParamsSubstr{s: psw, start: 0, length: 127})
}

func (t *TCPDF) _generateencryptionkey() {
		var hexsignature interface{}
	var tempencfile interface{}
	var seed interface{}
	var perms string
	var signature interface{}
	var f interface{}
	var i float64
	var tmparr interface{}
	var envelope_length interface{}
	var tempkeyfile interface{}
	var pkpermissions interface{}
	var pkprotection float64
	var recipient_bytes string
	var permissions interface{}
	var envelope interface{}
	var tmp interface{}
	keybytelen := t.encryptdata["Length"] / 8
	if !t.encryptdata["pubkey"] {
				// standard mode
				if t.encryptdata["mode"] == 3 {
								// AES-256
								// generate 256 bit random key
								t.encryptdata["key"] = Substr(&ParamsSubstr{s: hash("sha256", getRandomSeed(), true), start: 0, length: keybytelen})
								// truncate passwords
								t.encryptdata["user_password"] = t._fixAES256Password(t.encryptdata["user_password"])
								t.encryptdata["owner_password"] = t._fixAES256Password(t.encryptdata["owner_password"])
								// Compute U value
								t.encryptdata["U"] = t._Uvalue()
								// Compute UE value
								t.encryptdata["UE"] = t._UEvalue()
								// Compute O value
								t.encryptdata["O"] = t._Ovalue()
								// Compute OE value
								t.encryptdata["OE"] = t._OEvalue()
								// Compute P value
								t.encryptdata["P"] = t.encryptdata["protection"]
								// Computing the encryption dictionary's Perms (permissions) value
								perms = getEncPermissionsString(t.encryptdata["protection"])
								// bytes 0-3
								perms += Chr(255) + Chr(255) + Chr(255) + Chr(255)
								// bytes 4-7
								if t.encryptdata["CF"]["EncryptMetadata"] != nil && !t.encryptdata["CF"]["EncryptMetadata"] {
													// byte 8
													perms += "F"
								} else {
													perms += "T"
								}
								perms += "adb"
								// bytes 9-11
								perms += "nick"
								// bytes 12-15
								t.encryptdata["perms"] = _AESnopad(t.encryptdata["key"], perms)
				} else {
								// RC4-40, RC4-128, AES-128
								// Pad passwords
								t.encryptdata["user_password"] = Substr(&ParamsSubstr{s: t.encryptdata["user_password"] + enc_padding, start: 0, length: 32})
								t.encryptdata["owner_password"] = Substr(&ParamsSubstr{s: t.encryptdata["owner_password"] + enc_padding, start: 0, length: 32})
								// Compute O value
								t.encryptdata["O"] = t._Ovalue()
								// get default permissions (reverse byte order)
								permissions = getEncPermissionsString(t.encryptdata["protection"])
								// Compute encryption key
								tmp = _md5_16(t.encryptdata["user_password"] + t.encryptdata["O"] + permissions + t.encryptdata["fileid"])
								if t.encryptdata["mode"] > 0 {
													for i = 0;i < 50;i++ {
														tmp = _md5_16(Substr(&ParamsSubstr{s: tmp, start: 0, length: keybytelen}))
													}
								}
								t.encryptdata["key"] = Substr(&ParamsSubstr{s: tmp, start: 0, length: keybytelen})
								// Compute U value
								t.encryptdata["U"] = t._Uvalue()
								// Compute P value
								t.encryptdata["P"] = t.encryptdata["protection"]
				}
	} else {
				// Public-Key mode
				// random 20-byte seed
				seed = sha1(getRandomSeed(), true)
				recipient_bytes = ""
				for _, pubkey := range t.encryptdata["pubkeys"] {
					// for each public certificate
					if pubkey["p"] != nil {
										pkprotection = getUserPermissionCode(pubkey["p"], t.encryptdata["mode"])
					} else {
										pkprotection = t.encryptdata["protection"]
					}
					// get default permissions (reverse byte order)
					pkpermissions = getEncPermissionsString(pkprotection)
					// envelope data
					envelope = seed + pkpermissions
					// write the envelope data to a temporary file
					tempkeyfile = getObjFilename("key", t.file_id)
					f = fopenLocal(tempkeyfile, "wb")
					if !f {
										t.Error("Unable to create temporary key file: " + tempkeyfile)
					}
					envelope_length = len(envelope)
					fwrite(f, envelope, envelope_length)
					fclose(f)
					tempencfile = getObjFilename("enc", t.file_id)
					if !openssl_pkcs7_encrypt(tempkeyfile, tempencfile, pubkey["c"], []interface{}{
					}, PKCS7_BINARY | PKCS7_DETACHED) {
										t.Error("Unable to encrypt the file: " + tempkeyfile)
					}
					// read encryption signature
					signature = file_get_contents(tempencfile, false, nil, envelope_length)
					// extract signature
					signature = Substr(&ParamsSubstr{s: signature, start: strings.Index(signature, "Content-Disposition")})
					tmparr = strings.Split("\n\n", signature)
					signature = strings.TrimSpace(tmparr[1])
					tmparr = nil
					// decode signature
					signature = base64_decode(signature)
					// convert signature to hex
					hexsignature = current(unpack("H*", signature))
					// store signature on recipients array
					t.encryptdata["Recipients"] = append(t.encryptdata["Recipients"], hexsignature...)
					// The bytes of each item in the Recipients array of PKCS#7 objects in the order in which they appear in the array
					recipient_bytes += signature
				}
				// calculate encryption key
				if t.encryptdata["mode"] == 3 {
								// AES-256
								t.encryptdata["key"] = Substr(&ParamsSubstr{s: hash("sha256", seed + recipient_bytes, true), start: 0, length: keybytelen})
				} else {
								// RC4-40, RC4-128, AES-128
								t.encryptdata["key"] = Substr(&ParamsSubstr{s: sha1(seed + recipient_bytes, true), start: 0, length: keybytelen})
				}
	}

}

func (t *TCPDF) SetProtection(permissions interface{}, user_pass string, owner_pass string, mode float64, pubkeys interface{}) {
		permissions = []string{"print","modify","copy","annot-forms","fill-forms","extract","assemble","print-high"}
	user_pass = ""
	owner_pass = null
	mode = 0
	pubkeys = null
	if t.pdfa_mode {
				// encryption is not allowed in PDF/A mode
				return
	}

	t.encryptdata["protection"] = getUserPermissionCode(permissions, mode)
	if pubkeys != nil && IsArray(pubkeys) {
				// public-key mode
				t.encryptdata["pubkeys"] = pubkeys
				if mode == 0 {
								// public-Key Security requires at least 128 bit
								mode = 1
				}
				if !function_exists("openssl_pkcs7_encrypt") {
								t.Error("Public-Key Security requires openssl library.")
				}
				// Set Public-Key filter (available are: Entrust.PPKEF, Adobe.PPKLite, Adobe.PubSec)
				t.encryptdata["pubkey"] = true
				t.encryptdata["Filter"] = "Adobe.PubSec"
				t.encryptdata["StmF"] = "DefaultCryptFilter"
				t.encryptdata["StrF"] = "DefaultCryptFilter"
	} else {
				// standard mode (password mode)
				t.encryptdata["pubkey"] = false
				t.encryptdata["Filter"] = "Standard"
				t.encryptdata["StmF"] = "StdCF"
				t.encryptdata["StrF"] = "StdCF"
	}

	if mode > 1 {
				// AES
				if !extension_loaded("openssl") && !extension_loaded("mcrypt") {
								t.Error("AES encryption requires openssl or mcrypt extension (http://www.php.net/manual/en/mcrypt.requirements.php).")
				}
				if extension_loaded("openssl") && !slices.Contains(openssl_get_cipher_methods(), "aes-256-cbc") {
								t.Error("AES encryption requires openssl/aes-256-cbc cypher.")
				}
				if extension_loaded("mcrypt") && mcrypt_get_cipher_name(MCRYPT_RIJNDAEL_128) == false {
								t.Error("AES encryption requires MCRYPT_RIJNDAEL_128 cypher.")
				}
				if mode == 3 && !function_exists("hash") {
								// the Hash extension requires no external libraries and is enabled by default as of PHP 5.1.2.
								t.Error("AES 256 encryption requires HASH Message Digest Framework (http://www.php.net/manual/en/book.hash.php).")
				}
	}

	if owner_pass == nil {
				owner_pass = md5(getRandomSeed())
	}

	t.encryptdata["user_password"] = user_pass
	t.encryptdata["owner_password"] = owner_pass
	t.encryptdata["mode"] = mode
	switch mode {
	case 0:
		{
		// RC4 40 bit

		t.encryptdata["V"] = 1
		t.encryptdata["Length"] = 40
		t.encryptdata["CF"]["CFM"] = "V2"
		break
		}
	case 1:
		{
		// RC4 128 bit

		t.encryptdata["V"] = 2
		t.encryptdata["Length"] = 128
		t.encryptdata["CF"]["CFM"] = "V2"
		if t.encryptdata["pubkey"] {
						t.encryptdata["SubFilter"] = "adbe.pkcs7.s4"
						t.encryptdata["Recipients"] = []interface{}{
						}
		}

		break
		}
	case 2:
		{
		// AES 128 bit

		t.encryptdata["V"] = 4
		t.encryptdata["Length"] = 128
		t.encryptdata["CF"]["CFM"] = "AESV2"
		t.encryptdata["CF"]["Length"] = 16
		if t.encryptdata["pubkey"] {
						t.encryptdata["SubFilter"] = "adbe.pkcs7.s5"
						t.encryptdata["Recipients"] = []interface{}{
						}
		}

		break
		}
	case 3:
		{
		// AES 256 bit

		t.encryptdata["V"] = 5
		t.encryptdata["Length"] = 256
		t.encryptdata["CF"]["CFM"] = "AESV3"
		t.encryptdata["CF"]["Length"] = 32
		if t.encryptdata["pubkey"] {
						t.encryptdata["SubFilter"] = "adbe.pkcs7.s5"
						t.encryptdata["Recipients"] = []interface{}{
						}
		}

		break
		}
	}

	t.encrypted = true
	t.encryptdata["fileid"] = convertHexStringToString(t.file_id)
	t._generateencryptionkey()
}

func (t *TCPDF) StartTransform() {
		if t.state != 2 {
				return
	}

	t._outSaveGraphicsState()
	if t.inxobj {
				// we are inside an XObject template
				t.xobjects[t.xobjid]["transfmrk"] = append(t.xobjects[t.xobjid]["transfmrk"], len(t.xobjects[t.xobjid]["outdata"])...)
	} else {
				t.transfmrk[t.page] = append(t.transfmrk[t.page], t.pagelen[t.page]...)
	}

	t.transfmatrix_key++
	t.transfmatrix[t.transfmatrix_key] = []interface{}{
	}
}

func (t *TCPDF) StopTransform() {
		if t.state != 2 {
				return
	}

	t._outRestoreGraphicsState()
	if t.transfmatrix[t.transfmatrix_key] != nil {
				t.transfmatrix[t.transfmatrix_key] = t.transfmatrix[t.transfmatrix_key][:len(t.transfmatrix[t.transfmatrix_key])-1]
				t.transfmatrix_key--
	}

	if t.inxobj {
				// we are inside an XObject template
				t.xobjects[t.xobjid]["transfmrk"] = t.xobjects[t.xobjid]["transfmrk"][:len(t.xobjects[t.xobjid]["transfmrk"])-1]
	} else {
				t.transfmrk[t.page] = t.transfmrk[t.page][:len(t.transfmrk[t.page])-1]
	}

}

func (t *TCPDF) ScaleX(s_x float64, x float64, y float64) {
		x = ""
	y = ""
	t.Scale(s_x, 100, x, y)
}

func (t *TCPDF) ScaleY(s_y float64, x float64, y float64) {
		x = ""
	y = ""
	t.Scale(100, s_y, x, y)
}

func (t *TCPDF) ScaleXY(s float64, x float64, y float64) {
		x = ""
	y = ""
	t.Scale(s, s, x, y)
}

func (t *TCPDF) Scale(s_x float64, s_y float64, x float64, y float64) {
		x = null
	y = null
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	if s_x == 0 || s_y == 0 {
				t.Error("Please do not use values equal to zero for scaling")
	}

	y = t.h - y * t.k
	x *= t.k
	// calculate elements of transformation matrix

	s_x /= 100
	s_y /= 100
	tm := []interface{}{
	}
	tm[0] = s_x
	tm[1] = 0
	tm[2] = 0
	tm[3] = s_y
	tm[4] = x * 1 - s_x
	tm[5] = y * 1 - s_y
	// scale the coordinate system

	t.transform(tm)
}

func (t *TCPDF) MirrorH(x float64) {
		x = null
	t.Scale(-100, 100, x)
}

func (t *TCPDF) MirrorV(y float64) {
		y = null
	t.Scale(100, -100, nil, y)
}

func (t *TCPDF) MirrorP(x float64, y float64) {
		x = null
	y = null
	t.Scale(-100, -100, x, y)
}

func (t *TCPDF) MirrorL(angle float64, x float64, y float64) {
		angle = 0
	x = null
	y = null
	t.Scale(-100, 100, x, y)
	t.Rotate(-2 * angle - 90, x, y)
}

func (t *TCPDF) TranslateX(t_x float64) {
		t.Translate(t_x, 0)
}

func (t *TCPDF) TranslateY(t_y float64) {
		t.Translate(0, t_y)
}

func (t *TCPDF) Translate(t_x float64, t_y float64) {
		// calculate elements of transformation matrix

	tm := []interface{}{
	}
	tm[0] = 1
	tm[1] = 0
	tm[2] = 0
	tm[3] = 1
	tm[4] = t_x * t.k
	tm[5] = -t_y * t.k
	// translate the coordinate system

	t.transform(tm)
}

func (t *TCPDF) Rotate(angle float64, x float64, y float64) {
		x = null
	y = null
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	y = t.h - y * t.k
	x *= t.k
	// calculate elements of transformation matrix

	tm := []interface{}{
	}
	tm[0] = cos(deg2rad(angle))
	tm[1] = sin(deg2rad(angle))
	tm[2] = -tm[1]
	tm[3] = tm[0]
	tm[4] = x + tm[1] * y - tm[0] * x
	tm[5] = y - tm[0] * y - tm[1] * x
	// rotate the coordinate system around ($x,$y)

	t.transform(tm)
}

func (t *TCPDF) SkewX(angle_x float64, x float64, y float64) {
		x = null
	y = null
	t.Skew(angle_x, 0, x, y)
}

func (t *TCPDF) SkewY(angle_y float64, x float64, y float64) {
		x = null
	y = null
	t.Skew(0, angle_y, x, y)
}

func (t *TCPDF) Skew(angle_x float64, angle_y float64, x float64, y float64) {
		x = null
	y = null
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	if angle_x <= -90 || angle_x >= 90 || angle_y <= -90 || angle_y >= 90 {
				t.Error("Please use values between -90 and +90 degrees for Skewing.")
	}

	x *= t.k
	y = t.h - y * t.k
	// calculate elements of transformation matrix

	tm := []interface{}{
	}
	tm[0] = 1
	tm[1] = tan(deg2rad(angle_y))
	tm[2] = tan(deg2rad(angle_x))
	tm[3] = 1
	tm[4] = -tm[2] * y
	tm[5] = -tm[1] * x
	// skew the coordinate system

	t.transform(tm)
}

func (t *TCPDF) transform(tm interface{}) {
		var key interface{}
	if t.state != 2 {
				return
	}

	t._out(fmt.Sprintf("%f %f %f %f %f %f cm", tm[0], tm[1], tm[2], tm[3], tm[4], tm[5]))
	// add tranformation matrix

	t.transfmatrix[t.transfmatrix_key] = append(t.transfmatrix[t.transfmatrix_key], map[string]interface{}{
		"a": tm[0],
		"b": tm[1],
		"c": tm[2],
		"d": tm[3],
		"e": tm[4],
		"f": tm[5],
	}...)
	// update transformation mark

	if t.inxobj {
				// we are inside an XObject template
				if end(t.xobjects[t.xobjid]["transfmrk"]) != false {
								key = key(t.xobjects[t.xobjid]["transfmrk"])
								t.xobjects[t.xobjid]["transfmrk"][key] = len(t.xobjects[t.xobjid]["outdata"])
				}
	} else if end(t.transfmrk[t.page]) != false {
				key = key(t.transfmrk[t.page])
				t.transfmrk[t.page][key] = t.pagelen[t.page]
	}

}

func (t *TCPDF) SetLineWidth(width float64) {
		// Set line width

	t.lineWidth = width
	t.linestyleWidth = fmt.Sprintf("%f w", width * t.k)
	if t.state == 2 {
				t._out(t.linestyleWidth)
	}

}

func (t *TCPDF) GetLineWidth() float64 {
		return t.lineWidth
}

func (t *TCPDF) SetLineStyle(style interface{}, ret bool) string {
		var tab []interface{}
	var dash_string string
	var ja map[string]float64
	var ca map[string]float64
	ret = false
	s := ""
	// string to be returned

	if !IsArray(style) {
				return s
	}

	if style["width"] != nil {
				t.lineWidth = style["width"]
				t.linestyleWidth = fmt.Sprintf("%f w", style["width"] * t.k)
				s += t.linestyleWidth + " "
	}

	if style["cap"] != nil {
				ca = map[string]float64{
					"butt": 0,
					"round": 1,
					"square": 2,
				}
				if ca[style["cap"]] != nil {
								t.linestyleCap = ca[style["cap"]] + " J"
								s += t.linestyleCap + " "
				}
	}

	if style["join"] != nil {
				ja = map[string]float64{
					"miter": 0,
					"round": 1,
					"bevel": 2,
				}
				if ja[style["join"]] != nil {
								t.linestyleJoin = ja[style["join"]] + " j"
								s += t.linestyleJoin + " "
				}
	}

	if style["dash"] != nil {
				dash_string = ""
				if style["dash"] {
								if PregMatch(&ParamsPregMatch{Pattern: `^.+,`, Input: style["dash"]}) > 0 {
													tab = strings.Split(",", style["dash"])
								} else {
													tab = []interface{}{
														style["dash"],
													}
								}
								dash_string = ""
								for i, v := range tab {
									if i {
															dash_string += " "
									}
									dash_string += fmt.Sprintf("%f", v)
								}
				}
				if !style["phase"] != nil || !style["dash"] {
								style["phase"] = 0
				}
				t.linestyleDash = fmt.Sprintf("[%s] %f d", dash_string, style["phase"])
				s += t.linestyleDash + " "
	}

	if style["color"] != nil {
				s += t.SetDrawColorArray(style["color"], true) + " "
	}

	if !ret && t.state == 2 {
				t._out(s)
	}

	return s
}

func (t *TCPDF) _outPoint(x float64, y float64) {
		if t.state == 2 {
				t._out(fmt.Sprintf("%f %f m", x * t.k, t.h - y * t.k))
	}

}

func (t *TCPDF) _outLine(x float64, y float64) {
		if t.state == 2 {
				t._out(fmt.Sprintf("%f %f l", x * t.k, t.h - y * t.k))
	}

}

func (t *TCPDF) _outRect(x float64, y float64, w float64, h float64, op string) {
		if t.state == 2 {
				t._out(fmt.Sprintf("%f %f %f %f re %s", x * t.k, t.h - y * t.k, w * t.k, -h * t.k, op))
	}

}

func (t *TCPDF) _outCurve(x1 float64, y1 float64, x2 float64, y2 float64, x3 float64, y3 float64) {
		if t.state == 2 {
				t._out(fmt.Sprintf("%f %f %f %f %f %f c", x1 * t.k, t.h - y1 * t.k, x2 * t.k, t.h - y2 * t.k, x3 * t.k, t.h - y3 * t.k))
	}

}

func (t *TCPDF) _outCurveV(x2 float64, y2 float64, x3 float64, y3 float64) {
		if t.state == 2 {
				t._out(fmt.Sprintf("%f %f %f %f v", x2 * t.k, t.h - y2 * t.k, x3 * t.k, t.h - y3 * t.k))
	}

}

func (t *TCPDF) _outCurveY(x1 float64, y1 float64, x3 float64, y3 float64) {
		if t.state == 2 {
				t._out(fmt.Sprintf("%f %f %f %f y", x1 * t.k, t.h - y1 * t.k, x3 * t.k, t.h - y3 * t.k))
	}

}

func (t *TCPDF) Line(x1 float64, y1 float64, x2 float64, y2 float64, style interface{}) {
		style = []any{}
	if t.state != 2 {
				return
	}

	if IsArray(style) {
				t.SetLineStyle(style)
	}

	t._outPoint(x1, y1)
	t._outLine(x2, y2)
	t._out("S")
}

func (t *TCPDF) Rect(x float64, y float64, w float64, h float64, style string, border_style interface{}, fill_color interface{}) {
		var length interface{}
	var border_style2 
	var op interface{}
	var opnostroke map[string]string
	var i float64
	style = ""
	border_style = []any{}
	fill_color = []any{}
	if t.state != 2 {
				return
	}

	if Empty(style) {
				style = "S"
	}

	if !strings.Index(style, "F") == false && !Empty(fill_color) {
				// set background color
				t.SetFillColorArray(fill_color)
	}

	if !Empty(border_style) {
				if border_style["all"] != nil && !Empty(border_style["all"]) {
								// set global style for border
								t.SetLineStyle(border_style["all"])
								border_style = []interface{}{
								}
				} else {
								// remove stroke operator from style
								opnostroke = map[string]string{
									"S": "",
									"D": "",
									"s": "",
									"d": "",
									"B": "F",
									"FD": "F",
									"DF": "F",
									"B*": "F*",
									"F*D": "F*",
									"DF*": "F*",
									"b": "f",
									"fd": "f",
									"df": "f",
									"b*": "f*",
									"f*d": "f*",
									"df*": "f*",
								}
								if opnostroke[style] != nil {
													style = opnostroke[style]
								}
				}
	}

	if !Empty(style) {
				op = getPathPaintOperator(style)
				t._outRect(x, y, w, h, op)
	}

	if !Empty(border_style) {
				border_style2 = []interface{}{
				}
				for line, value := range border_style {
					length = len(line)
					for i = 0;i < length;i++ {
						border_style2[line[i]] = value
					}
				}
				border_style = border_style2
				if border_style["L"] != nil && border_style["L"] {
								t.Line(x, y, x, y + h, border_style["L"])
				}
				if border_style["T"] != nil && border_style["T"] {
								t.Line(x, y, x + w, y, border_style["T"])
				}
				if border_style["R"] != nil && border_style["R"] {
								t.Line(x + w, y, x + w, y + h, border_style["R"])
				}
				if border_style["B"] != nil && border_style["B"] {
								t.Line(x, y + h, x + w, y + h, border_style["B"])
				}
	}

}

func (t *TCPDF) Curve(x0 float64, y0 float64, x1 float64, y1 float64, x2 float64, y2 float64, x3 float64, y3 float64, style string, line_style interface{}, fill_color interface{}) {
		style = ""
	line_style = []any{}
	fill_color = []any{}
	if t.state != 2 {
				return
	}

	if !false == strings.Index(style, "F") && IsArray(fill_color) {
				t.SetFillColorArray(fill_color)
	}

	op := getPathPaintOperator(style)
	if line_style {
				t.SetLineStyle(line_style)
	}

	t._outPoint(x0, y0)
	t._outCurve(x1, y1, x2, y2, x3, y3)
	t._out(op)
}

func (t *TCPDF) Polycurve(x0 float64, y0 float64, segments []float64, style string, line_style interface{}, fill_color interface{}) {
		style = ""
	line_style = []any{}
	fill_color = []any{}
	if t.state != 2 {
				return
	}

	if !false == strings.Index(style, "F") && IsArray(fill_color) {
				t.SetFillColorArray(fill_color)
	}

	op := getPathPaintOperator(style)
	if op == "f" {
				line_style = []interface{}{
				}
	}

	if line_style {
				t.SetLineStyle(line_style)
	}

	t._outPoint(x0, y0)
	for _, segment := range segments {
		list(x1, y1, x2, y2, x3, y3) = segment
		t._outCurve(x1, y1, x2, y2, x3, y3)
	}

	t._out(op)
}

func (t *TCPDF) Ellipse(x0 float64, y0 float64, rx float64, ry float64, angle float64, astart float64, afinish float64, style string, line_style interface{}, fill_color interface{}, nc float64) {
		ry = 0
	angle = 0
	astart = 0
	afinish = 360
	style = ""
	line_style = []any{}
	fill_color = []any{}
	nc = 2
	if t.state != 2 {
				return
	}

	if empty_string(ry) || ry == 0 {
				ry = rx
	}

	if !false == strings.Index(style, "F") && IsArray(fill_color) {
				t.SetFillColorArray(fill_color)
	}

	op := getPathPaintOperator(style)
	if op == "f" {
				line_style = []interface{}{
				}
	}

	if line_style {
				t.SetLineStyle(line_style)
	}

	t._outellipticalarc(x0, y0, rx, ry, angle, astart, afinish, false, nc, true, true, false)
	t._out(op)
}

func (t *TCPDF) _outellipticalarc(xc float64, yc float64, rx float64, ry float64, xang float64, angs float64, angf float64, pie bool, nc float64, startpoint bool, ccw bool, svg bool) interface{} {
		var cx3 float64
	var cy1 float64
	var px2 float64
	var cy3 float64
	var cy2 float64
	var cx2 float64
	var cx1 float64
	var qy2 float64
	var qx2 float64
	var py2 float64
	var af float64
	var as float64
	xang = 0
	angs = 0
	angf = 360
	pie = false
	nc = 2
	startpoint = true
	ccw = true
	svg = false
	if rx <= 0 || ry < 0 {
				return
	}

	k := t.k
	if nc < 2 {
				nc = 2
	}

	xmin := 2147483647
	ymin := 2147483647
	xmax := 0
	ymax := 0
	if pie {
				// center of the arc
				t._outPoint(xc, yc)
	}

	xang = deg2rad(float64(xang))
	angs = deg2rad(float64(angs))
	angf = deg2rad(float64(angf))
	if svg {
				as = angs
				af = angf
	} else {
				as = atan2(sin(angs) / ry, cos(angs) / rx)
				af = atan2(sin(angf) / ry, cos(angf) / rx)
	}

	if as < 0 {
				as += 2 * M_PI
	}

	if af < 0 {
				af += 2 * M_PI
	}

	if ccw && as > af {
				// reverse rotation
				as -= 2 * M_PI
	} else if !ccw && as < af {
				// reverse rotation
				af -= 2 * M_PI
	}

	total_angle := af - as
	if nc < 2 {
				nc = 2
	}

	// total arcs to draw

	nc *= 2 * abs(total_angle) / M_PI
	nc = round(nc) + 1
	// angle of each arc

	arcang := total_angle / nc
	// center point in PDF coordinates

	x0 := xc
	y0 := t.h - yc
	// starting angle

	ang := as
	alpha := sin(arcang) * sqrt(4 + 3 * pow(tan(arcang / 2), 2)) - 1 / 3
	cos_xang := cos(xang)
	sin_xang := sin(xang)
	cos_ang := cos(ang)
	sin_ang := sin(ang)
	// first arc point

	px1 := x0 + rx * cos_xang * cos_ang - ry * sin_xang * sin_ang
	py1 := y0 + rx * sin_xang * cos_ang + ry * cos_xang * sin_ang
	// first Bezier control point

	qx1 := alpha * -rx * cos_xang * sin_ang - ry * sin_xang * cos_ang
	qy1 := alpha * -rx * sin_xang * sin_ang + ry * cos_xang * cos_ang
	if pie {
				// line from center to arc starting point
				t._outLine(px1, t.h - py1)
	} else if startpoint {
				// arc starting point
				t._outPoint(px1, t.h - py1)
	}

	// draw arcs

	for i := 1;i <= nc;i++ {
		// starting angle

		ang = as + i * arcang
		if i == nc {
						ang = af
		}

		cos_ang = cos(ang)
		sin_ang = sin(ang)
		// second arc point

		px2 = x0 + rx * cos_xang * cos_ang - ry * sin_xang * sin_ang
		py2 = y0 + rx * sin_xang * cos_ang + ry * cos_xang * sin_ang
		// second Bezier control point

		qx2 = alpha * -rx * cos_xang * sin_ang - ry * sin_xang * cos_ang
		qy2 = alpha * -rx * sin_xang * sin_ang + ry * cos_xang * cos_ang
		// draw arc

		cx1 = px1 + qx1
		cy1 = t.h - py1 + qy1
		cx2 = px2 - qx2
		cy2 = t.h - py2 - qy2
		cx3 = px2
		cy3 = t.h - py2
		t._outCurve(cx1, cy1, cx2, cy2, cx3, cy3)
		// get bounding box coordinates

		xmin = min(xmin, cx1, cx2, cx3)
		ymin = min(ymin, cy1, cy2, cy3)
		xmax = max(xmax, cx1, cx2, cx3)
		ymax = max(ymax, cy1, cy2, cy3)
		// move to next point

		px1 = px2
		py1 = py2
		qx1 = qx2
		qy1 = qy2
	}
	if pie {
				t._outLine(xc, yc)
				// get bounding box coordinates
				xmin = min(xmin, xc)
				ymin = min(ymin, yc)
				xmax = max(xmax, xc)
				ymax = max(ymax, yc)
	}

	return []float64{
		xmin,
		ymin,
		xmax,
		ymax,
	}
}

func (t *TCPDF) Circle(x0 float64, y0 float64, r float64, angstr float64, angend float64, style string, line_style interface{}, fill_color interface{}, nc float64) {
		angstr = 0
	angend = 360
	style = ""
	line_style = []any{}
	fill_color = []any{}
	nc = 2
	t.Ellipse(x0, y0, r, r, 0, angstr, angend, style, line_style, fill_color, nc)
}

func (t *TCPDF) PolyLine(p interface{}, style string, line_style interface{}, fill_color interface{}) {
		style = ""
	line_style = []any{}
	fill_color = []any{}
	t.Polygon(p, style, line_style, fill_color, false)
}

func (t *TCPDF) Polygon(p interface{}, style string, line_style interface{}, fill_color interface{}, closed bool) {
		var line_num float64
	var i float64
	style = ""
	line_style = []any{}
	fill_color = []any{}
	closed = true
	if t.state != 2 {
				return
	}

	nc := len(p)
	// number of coordinates

	np := nc / 2
	// number of points

	if closed {
				// close polygon by adding the first 2 points at the end (one line)
				for i = 0;i < 4;i++ {
					p[nc + i] = p[i]
				}
				// copy style for the last added line
				if line_style[0] != nil {
								line_style[np] = line_style[0]
				}
				nc += 4
	}

	if !false == strings.Index(style, "F") && IsArray(fill_color) {
				t.SetFillColorArray(fill_color)
	}

	op := getPathPaintOperator(style)
	if op == "f" {
				line_style = []interface{}{
				}
	}

	draw := true
	if line_style {
				if line_style["all"] != nil {
								t.SetLineStyle(line_style["all"])
				} else {
								draw = false
								if op == "B" {
													// draw fill
													op = "f"
													t._outPoint(p[0], p[1])
													for i = 2;i < nc;i = i + 2 {
														t._outLine(p[i], p[i + 1])
													}
													t._out(op)
								}
								// draw outline
								t._outPoint(p[0], p[1])
								for i = 2;i < nc;i = i + 2 {
									line_num = i / 2 - 1
									if line_style[line_num] != nil {
															if line_style[line_num] != 0 {
																						if IsArray(line_style[line_num]) {
																														t._out("S")
																														t.SetLineStyle(line_style[line_num])
																														t._outPoint(p[i - 2], p[i - 1])
																														t._outLine(p[i], p[i + 1])
																														t._out("S")
																														t._outPoint(p[i], p[i + 1])
																						} else {
																														t._outLine(p[i], p[i + 1])
																						}
															}
									} else {
															t._outLine(p[i], p[i + 1])
									}
								}
								t._out(op)
				}
	}

	if draw {
				t._outPoint(p[0], p[1])
				for i = 2;i < nc;i = i + 2 {
					t._outLine(p[i], p[i + 1])
				}
				t._out(op)
	}

}

func (t *TCPDF) RegularPolygon(x0 float64, y0 float64, r float64, ns float64, angle float64, draw_circle bool, style string, line_style interface{}, fill_color interface{}, circle_style string, circle_outLine_style interface{}, circle_fill_color interface{}) {
		var a_rad interface{}
	var a float64
	angle = 0
	draw_circle = false
	style = ""
	line_style = []any{}
	fill_color = []any{}
	circle_style = ""
	circle_outLine_style = []any{}
	circle_fill_color = []any{}
	if 3 > ns {
				ns = 3
	}

	if draw_circle {
				t.Circle(x0, y0, r, 0, 360, circle_style, circle_outLine_style, circle_fill_color)
	}

	p := []interface{}{
	}
	for i := 0;i < ns;i++ {
		a = angle + i * 360 / ns
		a_rad = deg2rad(float64(a))
		p = append(p, x0 + r * sin(a_rad)...)
		p = append(p, y0 + r * cos(a_rad)...)
	}
	t.Polygon(p, style, line_style, fill_color)
}

func (t *TCPDF) StarPolygon(x0 float64, y0 float64, r float64, nv float64, ng float64, angle float64, draw_circle bool, style string, line_style interface{}, fill_color interface{}, circle_style string, circle_outLine_style interface{}, circle_fill_color interface{}) {
		var a_rad interface{}
	var a float64
	angle = 0
	draw_circle = false
	style = ""
	line_style = []any{}
	fill_color = []any{}
	circle_style = ""
	circle_outLine_style = []any{}
	circle_fill_color = []any{}
	if nv < 2 {
				nv = 2
	}

	if draw_circle {
				t.Circle(x0, y0, r, 0, 360, circle_style, circle_outLine_style, circle_fill_color)
	}

	p2 := []interface{}{
	}
	visited := []interface{}{
	}
	for i := 0;i < nv;i++ {
		a = angle + i * 360 / nv
		a_rad = deg2rad(float64(a))
		p2 = append(p2, x0 + r * sin(a_rad)...)
		p2 = append(p2, y0 + r * cos(a_rad)...)
		visited = append(visited, false...)
	}
	p := []interface{}{
	}
	i = 0
		p = append(p, p2[i * 2]...)
	p = append(p, p2[i * 2 + 1]...)
	visited[i] = true
	i += ng
	i %= nv
 !visited[i]
	t.Polygon(p, style, line_style, fill_color)
}

func (t *TCPDF) RoundedRect(x float64, y float64, w float64, h float64, r float64, round_corner string, style string, border_style interface{}, fill_color interface{}) {
		round_corner = "1111"
	style = ""
	border_style = []any{}
	fill_color = []any{}
	t.RoundedRectXY(x, y, w, h, r, r, round_corner, style, border_style, fill_color)
}

func (t *TCPDF) RoundedRectXY(x float64, y float64, w float64, h float64, rx float64, ry float64, round_corner string, style string, border_style interface{}, fill_color interface{}) {
		round_corner = "1111"
	style = ""
	border_style = []any{}
	fill_color = []any{}
	if t.state != 2 {
				return
	}

	if round_corner == "0000" || rx == ry && rx == 0 {
				// Not rounded
				t.Rect(x, y, w, h, style, border_style, fill_color)
				return
	}

	// Rounded

	if !false == strings.Index(style, "F") && IsArray(fill_color) {
				t.SetFillColorArray(fill_color)
	}

	op := getPathPaintOperator(style)
	if op == "f" {
				border_style = []interface{}{
				}
	}

	if border_style {
				t.SetLineStyle(border_style)
	}

	MyArc := 4 / 3 * sqrt(2) - 1
	t._outPoint(x + rx, y)
	xc := x + w - rx
	yc := y + ry
	t._outLine(xc, y)
	if round_corner[0] {
				t._outCurve(xc + rx * MyArc, yc - ry, xc + rx, yc - ry * MyArc, xc + rx, yc)
	} else {
				t._outLine(x + w, y)
	}

	xc = x + w - rx
	yc = y + h - ry
	t._outLine(x + w, yc)
	if round_corner[1] {
				t._outCurve(xc + rx, yc + ry * MyArc, xc + rx * MyArc, yc + ry, xc, yc + ry)
	} else {
				t._outLine(x + w, y + h)
	}

	xc = x + rx
	yc = y + h - ry
	t._outLine(xc, y + h)
	if round_corner[2] {
				t._outCurve(xc - rx * MyArc, yc + ry, xc - rx, yc + ry * MyArc, xc - rx, yc)
	} else {
				t._outLine(x, y + h)
	}

	xc = x + rx
	yc = y + ry
	t._outLine(x, yc)
	if round_corner[3] {
				t._outCurve(xc - rx, yc - ry * MyArc, xc - rx * MyArc, yc - ry, xc, yc - ry)
	} else {
				t._outLine(x, y)
				t._outLine(x + rx, y)
	}

	t._out(op)
}

func (t *TCPDF) Arrow(x0 float64, y0 float64, x1 float64, y1 float64, head_style float64, arm_size float64, arm_angle float64) {
		head_style = 0
	arm_size = 5
	arm_angle = 15
	// getting arrow direction angle

	// 0 deg angle is when both arms go along X axis. angle grows clockwise.

	dir_angle := atan2(y0 - y1, x0 - x1)
	if dir_angle < 0 {
				dir_angle += 2 * M_PI
	}

	arm_angle = deg2rad(arm_angle)
	sx1 := x1
	sy1 := y1
	if head_style > 0 {
				// calculate the stopping point for the arrow shaft
				sx1 = x1 + arm_size - t.lineWidth * cos(dir_angle)
				sy1 = y1 + arm_size - t.lineWidth * sin(dir_angle)
	}

	// main arrow line / shaft

	t.Line(x0, y0, sx1, sy1)
	// left arrowhead arm tip

	x2L := x1 + arm_size * cos(dir_angle + arm_angle)
	y2L := y1 + arm_size * sin(dir_angle + arm_angle)
	// right arrowhead arm tip

	x2R := x1 + arm_size * cos(dir_angle - arm_angle)
	y2R := y1 + arm_size * sin(dir_angle - arm_angle)
	mode := "D"
	style := []interface{}{
	}
	switch head_style {
	case 0:
		{
		// draw only arrowhead arms

		mode = "D"
		style = []float64{
			1,
			1,
			0,
		}
		break
		}
	case 1:
		{
		// draw closed arrowhead, but no fill

		mode = "D"
		break
		}
	case 2:
		{
		// closed and filled arrowhead

		mode = "DF"
		break
		}
	case 3:
		{
		// filled arrowhead

		mode = "F"
		break
		}
	}

	t.Polygon([]float64{
		x2L,
		y2L,
		x1,
		y1,
		x2R,
		y2R,
	}, mode, style, []interface{}{
	})
}

func (t *TCPDF) SetDestination(name string, y float64, page interface{}, x float64) interface{} {
		y = -1
	page = ""
	x = -1
	// remove unsupported characters

	name = encodeNameObject(name)
	if empty_string(name) {
				return false
	}

	if y == -1 {
				y = t.GetY()
	} else if y < 0 {
				y = 0
	} else if y > t.h {
				y = t.h
	}

	if x == -1 {
				x = t.GetX()
	} else if x < 0 {
				x = 0
	} else if x > t.w {
				x = t.w
	}

	fixed := false
	if !Empty(page) && Substr(&ParamsSubstr{s: page, start: 0, length: 1}) == "*" {
				page = IntVal(Substr(&ParamsSubstr{s: page, start: 1}))
				// this page number will not be changed when moving/add/deleting pages
				fixed = true
	}

	if Empty(page) {
				page = t.PageNo()
				if Empty(page) {
								return
				}
	}

	t.dests[name] = map[string]interface{}{
		"x": x,
		"y": y,
		"p": page,
		"f": fixed,
	}
	return name
}

func (t *TCPDF) GetDestination() interface{} {
		return t.dests
}

func (t *TCPDF) _putdests() {
		if Empty(t.dests) {
				return
	}

	t.n_dests = t._newobj()
	out := " <<"
	for name, o := range t.dests {
		out += " /" + name + " " + fmt.Sprintf("[%u 0 R /XYZ %f %f null]", t.page_obj_id[o["p"]], o["x"] * t.k, t.pagedim[o["p"]]["h"] - o["y"] * t.k)
	}

	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
}

func (t *TCPDF) SetBookmark(txt string, level float64, y float64, page interface{}, style string, color interface{}, x float64, link interface{}) {
		level = 0
	y = -1
	page = ""
	style = ""
	color = []float64{0,0,0}
	x = -1
	link = ""
	t.Bookmark(txt, level, y, page, style, color, x, link)
}

func (t *TCPDF) Bookmark(txt string, level float64, y float64, page interface{}, style string, color interface{}, x float64, link interface{}) {
		var maxlevel float64
	var lastoutline float64
	level = 0
	y = -1
	page = ""
	style = ""
	color = []float64{0,0,0}
	x = -1
	link = ""
	if level < 0 {
				level = 0
	}

	if t.outlines[0] != nil {
				lastoutline = end(t.outlines)
				maxlevel = lastoutline["l"] + 1
	} else {
				maxlevel = 0
	}

	if level > maxlevel {
				level = maxlevel
	}

	if y == -1 {
				y = t.GetY()
	} else if y < 0 {
				y = 0
	} else if y > t.h {
				y = t.h
	}

	if x == -1 {
				x = t.GetX()
	} else if x < 0 {
				x = 0
	} else if x > t.w {
				x = t.w
	}

	fixed := false
	pageAsString := string(page)
	if pageAsString && pageAsString[0] == "*" {
				page = IntVal(Substr(&ParamsSubstr{s: page, start: 1}))
				// this page number will not be changed when moving/add/deleting pages
				fixed = true
	}

	if Empty(page) {
				page = t.PageNo()
				if Empty(page) {
								return
				}
	}

	outlines = append(outlines, map[string]interface{}{
		"t": txt,
		"l": level,
		"x": x,
		"y": y,
		"p": page,
		"f": fixed,
		"s": strings.ToUpper(style),
		,,
		=>,
		,,
		=>,
	}...)
}

func (t *TCPDF) sortBookmarks() {
		var outline_k interface{}
	// get sorting columns

	outline_p := []interface{}{
	}
	outline_y := []interface{}{
	}
	for key, row := range t.outlines {
		outline_p[key] = row["p"]
		outline_k[key] = key
	}

	// sort outlines by page and original position

	array_multisort(outline_p, SORT_NUMERIC, SORT_ASC, outline_k, SORT_NUMERIC, SORT_ASC, t.outlines)
}

func (t *TCPDF) _putbookmarks() {
		var color interface{}
	var l interface{}
	var jsa string
	var out string
	var style float64
	var filename string
	var title interface{}
	var oid interface{}
	var prev 
	var parent 
	nb := len(t.outlines)
	if nb == 0 {
				return
	}

	// sort bookmarks

	t.sortBookmarks()
	lru := []interface{}{
	}
	level := 0
	for i, o := range t.outlines {
		if o["l"] > 0 {
						parent = lru[o["l"] - 1]
						// Set parent and last pointers
						t.outlines[i]["parent"] = parent
						t.outlines[parent]["last"] = i
						if o["l"] > level {
											// Level increasing: set first pointer
											t.outlines[parent]["first"] = i
						}
		} else {
						t.outlines[i]["parent"] = nb
		}

		if o["l"] <= level && i > 0 {
						// Set prev and next pointers
						prev = lru[o["l"]]
						t.outlines[prev]["next"] = i
						t.outlines[i]["prev"] = prev
		}

		lru[o["l"]] = i
		level = o["l"]
	}

	// Outline items

	n := t.n + 1
	nltags := "/<br[\s]?\/>|<\/(blockquote|dd|dl|div|dt|h1|h2|h3|h4|h5|h6|hr|li|ol|p|pre|ul|tcpdf|table|tr|td)>/si"
	for i, o := range t.outlines {
		oid = t._newobj()
		// covert HTML title to string

		title = preg_replace(nltags, "\n", o["t"])
		title = preg_replace("/[\r]+/si", "", title)
		title = preg_replace("/[\n]+/si", "\n", title)
		title = strip_tags(title)
		title = t.StringTrim(title)
		out = "<</Title " + t._textstring(title, oid)
		out += " /Parent " + n + o["parent"] + " 0 R"
		if o["prev"] != nil {
						out += " /Prev " + n + o["prev"] + " 0 R"
		}

		if o["next"] != nil {
						out += " /Next " + n + o["next"] + " 0 R"
		}

		if o["first"] != nil {
						out += " /First " + n + o["first"] + " 0 R"
		}

		if o["last"] != nil {
						out += " /Last " + n + o["last"] + " 0 R"
		}

		if o["u"] != nil && !Empty(o["u"]) {
						// link
						if is_string(o["u"]) {
											if o["u"][0] == "#" {
																	// internal destination
																	out += " /Dest /" + encodeNameObject(Substr(&ParamsSubstr{s: o["u"], start: 1}))
											} else if o["u"][0] == "%" {
																	// embedded PDF file
																	filename = basename(Substr(&ParamsSubstr{s: o["u"], start: 1}))
																	out += " /A <</S /GoToE /D [0 /Fit] /NewWindow true /T << /R /C /P " + o["p"] - 1 + " /A " + t.embeddedfiles[filename]["a"] + " >> >>"
											} else if o["u"][0] == "*" {
																	// embedded generic file
																	filename = basename(Substr(&ParamsSubstr{s: o["u"], start: 1}))
																	jsa = "var D=event.target.doc;var MyData=D.dataObjects;for (var i in MyData) if (MyData[i].path=="" + filename + "") D.exportDataObject( { cName : MyData[i].name, nLaunch : 2});"
																	out += " /A <</S /JavaScript /JS " + t._textstring(jsa, oid) + ">>"
											} else {
																	// external URI link
																	out += " /A <</S /URI /URI " + t._datastring(t.Unhtmlentities(o["u"]), oid) + ">>"
											}
						} else if t.links[o["u"]] != nil {
											// internal link ID
											l = t.links[o["u"]]
											if t.page_obj_id[l["p"]] != nil {
																	out += fmt.Sprintf(" /Dest [%u 0 R /XYZ 0 %f null]", t.page_obj_id[l["p"]], t.pagedim[l["p"]]["h"] - l["y"] * t.k)
											}
						}
		} else if t.page_obj_id[o["p"]] != nil {
						// link to a page
						out += " " + fmt.Sprintf("/Dest [%u 0 R /XYZ %f %f null]", t.page_obj_id[o["p"]], o["x"] * t.k, t.pagedim[o["p"]]["h"] - o["y"] * t.k)
		}

		// set font style

		style = 0
		if !Empty(o["s"]) {
						// bold
						if strings.Index(o["s"], "B") != false {
											style |= 2
						}
						// oblique
						if strings.Index(o["s"], "I") != false {
											style |= 1
						}
		}

		out += fmt.Sprintf(" /F %d", style)
		// set bookmark color

		if o["c"] != nil && IsArray(o["c"]) && len(o["c"]) == 3 {
						color = array_values(o["c"])
						out += fmt.Sprintf(" /C [%f %f %f]", color[0] / 255, color[1] / 255, color[2] / 255)
		} else {
						// black
						out += " /C [0.0 0.0 0.0]"
		}

		out += " /Count 0"
		// normally closed item

		out += " >>"
		out += "\n" + "endobj"
		t._out(out)
	}

	// Outline root

	t.outlineRoot = t._newobj()
	t._out("<< /Type /Outlines /First " + n + " 0 R /Last " + n + lru[0] + " 0 R >>" + "\n" + "endobj")
}

func (t *TCPDF) IncludeJS(script string) {
		t.javascript += script
}

func (t *TCPDF) AddJavascriptObject(script string, onload bool) float64 {
		onload = false
	if t.pdfa_mode {
				// javascript is not allowed in PDF/A mode
				return false
	}

	t.n++
	t.js_objects[t.n] = map[string]interface{}{
		"n": t.n,
		"js": script,
		"onload": onload,
	}
	return t.n
}

func (t *TCPDF) _putjavascript() {
		var out string
	var obj_id interface{}
	var jsb string
	var jsa string
	if t.pdfa_mode || Empty(t.javascript) && Empty(t.js_objects) {
				return
	}

	if strings.Index(t.javascript, "this.addField") > 0 {
				if !t.ur["enabled"] {
								// $this->setUserRights();
				}
				// the following two lines are used to avoid form fields duplication after saving
				// The addField method only works when releasing user rights (UR3)
				jsa = fmt.Sprintf("ftcpdfdocsaved=this.addField('%s','%s',%d,[%f,%f,%f,%f]);", "tcpdfdocsaved", "text", 0, 0, 1, 0, 1)
				jsb = "getField('tcpdfdocsaved').value='saved';"
				t.javascript = jsa + "\n" + t.javascript + "\n" + jsb
	}

	// name tree for javascript

	t.n_js = "<< /Names ["
	if !Empty(t.javascript) {
				t.n_js += " (EmbeddedJS) " + t.n + 1 + " 0 R"
	}

	if !Empty(t.js_objects) {
				for key, val := range t.js_objects {
					if val["onload"] {
										t.n_js += " (JS" + key + ") " + key + " 0 R"
					}
				}
	}

	t.n_js += " ] >>"
	// default Javascript object

	if !Empty(t.javascript) {
				obj_id = t._newobj()
				out = "<< /S /JavaScript"
				out += " /JS " + t._textstring(t.javascript, obj_id)
				out += " >>"
				out += "\n" + "endobj"
				t._out(out)
	}

	// additional Javascript objects

	if !Empty(t.js_objects) {
				for key, val := range t.js_objects {
					out = t._getobj(key) + "\n" + " << /S /JavaScript /JS " + t._textstring(val["js"], key) + " >>" + "\n" + "endobj"
					t._out(out)
				}
	}

}

func (t *TCPDF) _addfield(_type interface{}, name string, x float64, y float64, w float64, h float64, prop interface{}) {
		var val string
	if t.rtl {
				x = x - w
	}

	// the followind avoid fields duplication after saving the document

	t.javascript += "if (getField('tcpdfdocsaved').value != 'saved') {"
	k := t.k
	t.javascript += fmt.Sprintf("f" + name + "=this.addField('%s','%s',%u,[%f,%f,%f,%f]);", name, _type, t.PageNo() - 1, x * k, t.h - y * k + 1, x + w * k, t.h - y - h * k + 1) + "\n"
	t.javascript += "f" + name + ".textSize=" + t.fontSizePt + ";\n"
	for key, val := range prop {
		if strcmp(Substr(&ParamsSubstr{s: key, start: -5}), "Color") == 0 {
						val = _JScolor(val)
		} else {
						val = "'" + val + "'"
		}

		t.javascript += "f" + name + "." + key + "=" + val + ";\n"
	}

	if t.rtl {
				t.x -= w
	} else {
				t.x += w
	}

	t.javascript += "}"
}

func (t *TCPDF) SetFormDefaultProp(prop interface{}) {
		prop = []any{}
	t.default_form_prop = prop
}

func (t *TCPDF) GetFormDefaultProp() interface{} {
		return t.default_form_prop
}

func (t *TCPDF) TextField(name string, w float64, h float64, prop interface{}, opt interface{}, x float64, y float64, js bool) {
		prop = []any{}
	opt = []any{}
	x = null
	y = null
	js = false
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	if js {
				t._addfield("text", name, x, y, w, h, prop)
				return
	}

	// get default style

	prop = append(t.GetFormDefaultProp(), prop...)
	// get annotation data

	popt := getAnnotOptFromJSProp(prop, t.spot_colors, t.rtl)
	// set default appearance stream

	t.annotation_fonts[t.currentFont["fontkey"]] = t.currentFont["i"]
	fontstyle := fmt.Sprintf("/F%d %f Tf %s", t.currentFont["i"], t.fontSizePt, t.textColor)
	popt["da"] = fontstyle
	// build appearance stream

	popt["ap"] = []interface{}{
	}
	popt["ap"]["n"] = "/Tx BMC q " + fontstyle + " "
	text := ""
	if prop["value"] != nil && !Empty(prop["value"]) {
				text = prop["value"]
	} else if opt["v"] != nil && !Empty(opt["v"]) {
				text = opt["v"]
	}

	tmpid := t.StartTemplate(w, h, false)
	align := ""
	if popt["q"] != nil {
				switch popt["q"] {
				case 0:
					{
					align = "L"
					break
					}
				case 1:
					{
					align = "C"
					break
					}
				case 2:
					{
					align = "R"
					break
					}
				default:
				}
	}

	t.MultiCell(w, h, text, 0, align, false, 0, 0, 0, true, 0, false, true, 0, "T", false)
	t.EndTemplate()
	t.n--
	popt["ap"]["n"] += t.xobjects[tmpid]["outdata"]
	delete(t.xobjects, tmpid)
	popt["ap"]["n"] += "Q EMC"
	// merge options

	opt = append(popt, opt...)
	// remove some conflicting options

	delete(opt, "bs")
	// set remaining annotation data

	opt["Subtype"] = "Widget"
	opt["ft"] = "Tx"
	opt["t"] = name
	// Additional annotation's parameters (check _putannotsobj() method):

	// $opt['f']

	// $opt['as']

	// $opt['bs']

	// $opt['be']

	// $opt['c']

	// $opt['border']

	// $opt['h']

	// $opt['mk'];

	// $opt['mk']['r']

	// $opt['mk']['bc'];

	// $opt['mk']['bg'];

	delete(opt, "mk"]["ca")
	delete(opt, "mk"]["rc")
	delete(opt, "mk"]["ac")
	delete(opt, "mk"]["i")
	delete(opt, "mk"]["ri")
	delete(opt, "mk"]["ix")
	delete(opt, "mk"]["if")
	// $opt['mk']['if']['sw'];

	// $opt['mk']['if']['s'];

	// $opt['mk']['if']['a'];

	// $opt['mk']['if']['fb'];

	delete(opt, "mk"]["tp")
	// $opt['tu']

	// $opt['tm']

	// $opt['ff']

	// $opt['v']

	// $opt['dv']

	// $opt['a']

	// $opt['aa']

	// $opt['q']

	t.Annotation(x, y, w, h, name, opt, 0)
	if t.rtl {
				t.x -= w
	} else {
				t.x += w
	}

}

func (t *TCPDF) RadioButton(name string, w float64, prop interface{}, opt float64, onvalue string, checked bool, x float64, y float64, js bool) {
		var defval string
	prop = []any{}
	opt = []any{}
	onvalue = "On"
	checked = false
	x = null
	y = null
	js = false
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(w, x, y)
	if js {
				t._addfield("radiobutton", name, x, y, w, w, prop)
				return
	}

	if empty_string(onvalue) {
				onvalue = "On"
	}

	if checked {
				defval = onvalue
	} else {
				defval = "Off"
	}

	// set font

	font := "zapfdingbats"
	if t.pdfa_mode {
				// all fonts must be embedded
				font = "pdfa" + font
	}

	t.AddFont(font)
	tmpfont := t.getFontBuffer(font)
	// set data for parent group

	if !t.radiobutton_groups[t.page] != nil {
				t.radiobutton_groups[t.page] = []interface{}{
				}
	}

	if !t.radiobutton_groups[t.page][name] != nil {
				t.radiobutton_groups[t.page][name] = []interface{}{
				}
				t.n++
				t.radiobutton_groups[t.page][name]["n"] = t.n
				radio_groups = append(radio_groups, t.n...)
	}

	kid := t.n + 1
	// save object ID to be added on Kids entry on parent object

	t.radiobutton_groups[t.page][name] = append(t.radiobutton_groups[t.page][name], map[string]interface{}{
		"kid": kid,
		"def": defval,
	}...)
	// get default style

	prop = append(t.GetFormDefaultProp(), prop...)
	prop["NoToggleToOff"] = "true"
	prop["Radio"] = "true"
	prop["borderStyle"] = "inset"
	// get annotation data

	popt := getAnnotOptFromJSProp(prop, t.spot_colors, t.rtl)
	// set additional default options

	t.annotation_fonts[tmpfont["fontkey"]] = tmpfont["i"]
	fontstyle := fmt.Sprintf("/F%d %f Tf %s", tmpfont["i"], t.fontSizePt, t.textColor)
	popt["da"] = fontstyle
	// build appearance stream

	popt["ap"] = []interface{}{
	}
	popt["ap"]["n"] = []interface{}{
	}
	fx := w - t.GetAbsFontMeasure(tmpfont["cw"][108]) / 2 * t.k
	fy := w - tmpfont["desc"]["Ascent"] - tmpfont["desc"]["Descent"] * t.fontSizePt / 1000 / t.k * t.k
	popt["ap"]["n"][onvalue] = fmt.Sprintf("q %s BT /F%d %f Tf %f %f Td (" + Chr(108) + ") Tj ET Q", t.textColor, tmpfont["i"], t.fontSizePt, fx, fy)
	popt["ap"]["n"]["Off"] = fmt.Sprintf("q %s BT /F%d %f Tf %f %f Td (" + Chr(109) + ") Tj ET Q", t.textColor, tmpfont["i"], t.fontSizePt, fx, fy)
	if !popt["mk"] != nil {
				popt["mk"] = []interface{}{
				}
	}

	popt["mk"]["ca"] = "(l)"
	// merge options

	opt = append(popt, opt...)
	// set remaining annotation data

	opt["Subtype"] = "Widget"
	opt["ft"] = "Btn"
	if checked {
				opt["v"] = []string{
					"/" + onvalue,
				}
				opt["as"] = onvalue
	} else {
				opt["as"] = "Off"
	}

	// store readonly flag

	if !t.radiobutton_groups[t.page][name]["#readonly#"] != nil {
				t.radiobutton_groups[t.page][name]["#readonly#"] = false
	}

	t.radiobutton_groups[t.page][name]["#readonly#"] |= opt["f"] & 64
	t.Annotation(x, y, w, w, name, opt, 0)
	if t.rtl {
				t.x -= w
	} else {
				t.x += w
	}

}

func (t *TCPDF) ListBox(name string, w float64, h float64, values interface{}, prop interface{}, opt interface{}, x float64, y float64, js bool) {
		var s string
	prop = []any{}
	opt = []any{}
	x = null
	y = null
	js = false
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	if js {
				t._addfield("listbox", name, x, y, w, h, prop)
				s = ""
				for _, value := range values {
					if IsArray(value) {
										s += ",[\'" + addslashes(value[1]) + "\',\'" + addslashes(value[0]) + "\']"
					} else {
										s += ",[\'" + addslashes(value) + "\',\'" + addslashes(value) + "\']"
					}
				}
				t.javascript += "f" + name + ".setItems(" + Substr(&ParamsSubstr{s: s, start: 1}) + ");" + "\n"
				return
	}

	// get default style

	prop = append(t.GetFormDefaultProp(), prop...)
	// get annotation data

	popt := getAnnotOptFromJSProp(prop, t.spot_colors, t.rtl)
	// set additional default values

	t.annotation_fonts[t.currentFont["fontkey"]] = t.currentFont["i"]
	fontstyle := fmt.Sprintf("/F%d %f Tf %s", t.currentFont["i"], t.fontSizePt, t.textColor)
	popt["da"] = fontstyle
	// build appearance stream

	popt["ap"] = []interface{}{
	}
	popt["ap"]["n"] = "/Tx BMC q " + fontstyle + " "
	text := ""
	for _, item := range values {
		if IsArray(item) {
						text += item[1] + "\n"
		} else {
						text += item + "\n"
		}

	}

	tmpid := t.StartTemplate(w, h, false)
	t.MultiCell(w, h, text, 0, "", false, 0, 0, 0, true, 0, false, true, 0, "T", false)
	t.EndTemplate()
	t.n--
	popt["ap"]["n"] += t.xobjects[tmpid]["outdata"]
	delete(t.xobjects, tmpid)
	popt["ap"]["n"] += "Q EMC"
	// merge options

	opt = append(popt, opt...)
	// set remaining annotation data

	opt["Subtype"] = "Widget"
	opt["ft"] = "Ch"
	opt["t"] = name
	opt["opt"] = values
	delete(opt, "mk"]["ca")
	delete(opt, "mk"]["rc")
	delete(opt, "mk"]["ac")
	delete(opt, "mk"]["i")
	delete(opt, "mk"]["ri")
	delete(opt, "mk"]["ix")
	delete(opt, "mk"]["if")
	delete(opt, "mk"]["tp")
	t.Annotation(x, y, w, h, name, opt, 0)
	if t.rtl {
				t.x -= w
	} else {
				t.x += w
	}

}

func (t *TCPDF) ComboBox(name string, w float64, h float64, values interface{}, prop interface{}, opt interface{}, x float64, y float64, js bool) {
		var s string
	prop = []any{}
	opt = []any{}
	x = null
	y = null
	js = false
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	if js {
				t._addfield("combobox", name, x, y, w, h, prop)
				s = ""
				for _, value := range values {
					if IsArray(value) {
										s += ",[\'" + addslashes(value[1]) + "\',\'" + addslashes(value[0]) + "\']"
					} else {
										s += ",[\'" + addslashes(value) + "\',\'" + addslashes(value) + "\']"
					}
				}
				t.javascript += "f" + name + ".setItems(" + Substr(&ParamsSubstr{s: s, start: 1}) + ");" + "\n"
				return
	}

	// get default style

	prop = append(t.GetFormDefaultProp(), prop...)
	prop["Combo"] = true
	// get annotation data

	popt := getAnnotOptFromJSProp(prop, t.spot_colors, t.rtl)
	// set additional default options

	t.annotation_fonts[t.currentFont["fontkey"]] = t.currentFont["i"]
	fontstyle := fmt.Sprintf("/F%d %f Tf %s", t.currentFont["i"], t.fontSizePt, t.textColor)
	popt["da"] = fontstyle
	// build appearance stream

	popt["ap"] = []interface{}{
	}
	popt["ap"]["n"] = "/Tx BMC q " + fontstyle + " "
	text := ""
	for _, item := range values {
		if IsArray(item) {
						text += item[1] + "\n"
		} else {
						text += item + "\n"
		}

	}

	tmpid := t.StartTemplate(w, h, false)
	t.MultiCell(w, h, text, 0, "", false, 0, 0, 0, true, 0, false, true, 0, "T", false)
	t.EndTemplate()
	t.n--
	popt["ap"]["n"] += t.xobjects[tmpid]["outdata"]
	delete(t.xobjects, tmpid)
	popt["ap"]["n"] += "Q EMC"
	// merge options

	opt = append(popt, opt...)
	// set remaining annotation data

	opt["Subtype"] = "Widget"
	opt["ft"] = "Ch"
	opt["t"] = name
	opt["opt"] = values
	delete(opt, "mk"]["ca")
	delete(opt, "mk"]["rc")
	delete(opt, "mk"]["ac")
	delete(opt, "mk"]["i")
	delete(opt, "mk"]["ri")
	delete(opt, "mk"]["ix")
	delete(opt, "mk"]["if")
	delete(opt, "mk"]["tp")
	t.Annotation(x, y, w, h, name, opt, 0)
	if t.rtl {
				t.x -= w
	} else {
				t.x += w
	}

}

func (t *TCPDF) CheckBox(name string, w float64, checked bool, prop interface{}, opt interface{}, onvalue string, x float64, y float64, js bool) {
		checked = false
	prop = []any{}
	opt = []any{}
	onvalue = "Yes"
	x = null
	y = null
	js = false
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(w, x, y)
	if js {
				t._addfield("checkbox", name, x, y, w, w, prop)
				return
	}

	if !prop["value"] != nil {
				prop["value"] = []string{
					"Yes",
				}
	}

	// get default style

	prop = append(t.GetFormDefaultProp(), prop...)
	prop["borderStyle"] = "inset"
	// get annotation data

	popt := getAnnotOptFromJSProp(prop, t.spot_colors, t.rtl)
	// set additional default options

	font := "zapfdingbats"
	if t.pdfa_mode {
				// all fonts must be embedded
				font = "pdfa" + font
	}

	t.AddFont(font)
	tmpfont := t.getFontBuffer(font)
	t.annotation_fonts[tmpfont["fontkey"]] = tmpfont["i"]
	fontstyle := fmt.Sprintf("/F%d %f Tf %s", tmpfont["i"], t.fontSizePt, t.textColor)
	popt["da"] = fontstyle
	// build appearance stream

	popt["ap"] = []interface{}{
	}
	popt["ap"]["n"] = []interface{}{
	}
	fx := w - t.GetAbsFontMeasure(tmpfont["cw"][110]) / 2 * t.k
	fy := w - tmpfont["desc"]["Ascent"] - tmpfont["desc"]["Descent"] * t.fontSizePt / 1000 / t.k * t.k
	popt["ap"]["n"]["Yes"] = fmt.Sprintf("q %s BT /F%d %f Tf %f %f Td (" + Chr(110) + ") Tj ET Q", t.textColor, tmpfont["i"], t.fontSizePt, fx, fy)
	popt["ap"]["n"]["Off"] = fmt.Sprintf("q %s BT /F%d %f Tf %f %f Td (" + Chr(111) + ") Tj ET Q", t.textColor, tmpfont["i"], t.fontSizePt, fx, fy)
	// merge options

	opt = append(popt, opt...)
	// set remaining annotation data

	opt["Subtype"] = "Widget"
	opt["ft"] = "Btn"
	opt["t"] = name
	if empty_string(onvalue) {
				onvalue = "Yes"
	}

	opt["opt"] = []string{
		onvalue,
	}
	if checked {
				opt["v"] = []string{
					"/Yes",
				}
				opt["as"] = "Yes"
	} else {
				opt["v"] = []string{
					"/Off",
				}
				opt["as"] = "Off"
	}

	t.Annotation(x, y, w, w, name, opt, 0)
	if t.rtl {
				t.x -= w
	} else {
				t.x += w
	}

}

func (t *TCPDF) Button(name string, w float64, h float64, caption string, action interface{}, prop interface{}, opt interface{}, x float64, y float64, js bool) {
		var js_obj_id interface{}
	var ff float64
	var bmode []string
	prop = []any{}
	opt = []any{}
	x = null
	y = null
	js = false
	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	if js {
				t._addfield("button", name, t.x, t.y, w, h, prop)
				t.javascript += "f" + name + ".buttonSetCaption('" + addslashes(caption) + "');\n"
				t.javascript += "f" + name + ".setAction('MouseUp','" + addslashes(action) + "');\n"
				t.javascript += "f" + name + ".highlight='push';\n"
				t.javascript += "f" + name + ".print=false;\n"
				return
	}

	// get default style

	prop = append(t.GetFormDefaultProp(), prop...)
	prop["Pushbutton"] = "true"
	prop["highlight"] = "push"
	prop["display"] = "display.noPrint"
	// get annotation data

	popt := getAnnotOptFromJSProp(prop, t.spot_colors, t.rtl)
	t.annotation_fonts[t.currentFont["fontkey"]] = t.currentFont["i"]
	fontstyle := fmt.Sprintf("/F%d %f Tf %s", t.currentFont["i"], t.fontSizePt, t.textColor)
	popt["da"] = fontstyle
	// build appearance stream

	popt["ap"] = []interface{}{
	}
	popt["ap"]["n"] = "/Tx BMC q " + fontstyle + " "
	tmpid := t.StartTemplate(w, h, false)
	bw := 2 / t.k
	// border width

	border := map[string]map[string]interface{}{
		"L": map[string]interface{}{
			"width": bw,
			"cap": "square",
			"join": "miter",
			"dash": 0,
			"color": []float64{
				231,
			},
		},
		"R": map[string]interface{}{
			"width": bw,
			"cap": "square",
			"join": "miter",
			"dash": 0,
			"color": []float64{
				51,
			},
		},
		"T": map[string]interface{}{
			"width": bw,
			"cap": "square",
			"join": "miter",
			"dash": 0,
			"color": []float64{
				231,
			},
		},
		"B": map[string]interface{}{
			"width": bw,
			"cap": "square",
			"join": "miter",
			"dash": 0,
			"color": []float64{
				51,
			},
		},
	}
	t.SetFillColor(204)
	t.Cell(w, h, caption, border, 0, "C", true, "", 1, false, "T", "M")
	t.EndTemplate()
	t.n--
	popt["ap"]["n"] += t.xobjects[tmpid]["outdata"]
	delete(t.xobjects, tmpid)
	popt["ap"]["n"] += "Q EMC"
	// set additional default options

	if !popt["mk"] != nil {
				popt["mk"] = []interface{}{
				}
	}

	ann_obj_id := t.n + 1
	if !Empty(action) && !IsArray(action) {
				ann_obj_id = t.n + 2
	}

	popt["mk"]["ca"] = t._textstring(caption, ann_obj_id)
	popt["mk"]["rc"] = t._textstring(caption, ann_obj_id)
	popt["mk"]["ac"] = t._textstring(caption, ann_obj_id)
	// merge options

	opt = append(popt, opt...)
	// set remaining annotation data

	opt["Subtype"] = "Widget"
	opt["ft"] = "Btn"
	opt["t"] = caption
	opt["v"] = name
	if !Empty(action) {
				if IsArray(action) {
								// form action options as on section 12.7.5 of PDF32000_2008.
								opt["aa"] = "/D <<"
								bmode = []string{
									"SubmitForm",
									"ResetForm",
									"ImportData",
								}
								for key, val := range action {
									if key == "S" && slices.Contains(bmode, val) {
															opt["aa"] += " /S /" + val
									} else if key == "F" && !Empty(val) {
															opt["aa"] += " /F " + t._datastring(val, ann_obj_id)
									} else if key == "Fields" && IsArray(val) && !Empty(val) {
															opt["aa"] += " /Fields ["
															for _, field := range val {
																opt["aa"] += " " + t._textstring(field, ann_obj_id)
															}
															opt["aa"] += "]"
									} else if key == "Flags" {
															ff = 0
															if IsArray(val) {
																						for _, flag := range val {
																							switch flag {
																							case "Include/Exclude":
																								{
																								ff += 1 < <
																								0
																								break
																								}
																							case "IncludeNoValueFields":
																								{
																								ff += 1 < <
																								1
																								break
																								}
																							case "ExportFormat":
																								{
																								ff += 1 < <
																								2
																								break
																								}
																							case "GetMethod":
																								{
																								ff += 1 < <
																								3
																								break
																								}
																							case "SubmitCoordinates":
																								{
																								ff += 1 < <
																								4
																								break
																								}
																							case "XFDF":
																								{
																								ff += 1 < <
																								5
																								break
																								}
																							case "IncludeAppendSaves":
																								{
																								ff += 1 < <
																								6
																								break
																								}
																							case "IncludeAnnotations":
																								{
																								ff += 1 < <
																								7
																								break
																								}
																							case "SubmitPDF":
																								{
																								ff += 1 < <
																								8
																								break
																								}
																							case "CanonicalFormat":
																								{
																								ff += 1 < <
																								9
																								break
																								}
																							case "ExclNonUserAnnots":
																								{
																								ff += 1 < <
																								10
																								break
																								}
																							case "ExclFKey":
																								{
																								ff += 1 < <
																								11
																								break
																								}
																							case "EmbedForm":
																								{
																								ff += 1 < <
																								13
																								break
																								}
																							}
																						}
															} else {
																						ff = IntVal(val)
															}
															opt["aa"] += " /Flags " + ff
									}
								}
								opt["aa"] += " >>"
				} else {
								// Javascript action or raw action command
								js_obj_id = t.AddJavascriptObject(action)
								opt["aa"] = "/D " + js_obj_id + " 0 R"
				}
	}

	t.Annotation(x, y, w, h, name, opt, 0)
	if t.rtl {
				t.x -= w
	} else {
				t.x += w
	}

}

func (t *TCPDF) _putsignature() {
		if !t.sign || !t.signature_data["cert_type"] != nil {
				return
	}

	sigobjid := t.sig_obj_id + 1
	out := t._getobj(sigobjid) + "\n"
	out += "<< /Type /Sig"
	out += " /Filter /Adobe.PPKLite"
	out += " /SubFilter /adbe.pkcs7.detached"
	out += " " + byterange_string
	out += " /Contents<" + str_repeat("0", t.signature_max_length) + ">"
	if Empty(t.signature_data["approval"]) || t.signature_data["approval"] != "A" {
				out += " /Reference ["
				// array of signature reference dictionaries
				out += " << /Type /SigRef"
				if t.signature_data["cert_type"] > 0 {
								out += " /TransformMethod /DocMDP"
								out += " /TransformParams <<"
								out += " /Type /TransformParams"
								out += " /P " + t.signature_data["cert_type"]
								out += " /V /1.2"
				} else {
								out += " /TransformMethod /UR3"
								out += " /TransformParams <<"
								out += " /Type /TransformParams"
								out += " /V /2.2"
								if !empty_string(t.ur["document"]) {
													out += " /Document[" + t.ur["document"] + "]"
								}
								if !empty_string(t.ur["form"]) {
													out += " /Form[" + t.ur["form"] + "]"
								}
								if !empty_string(t.ur["signature"]) {
													out += " /Signature[" + t.ur["signature"] + "]"
								}
								if !empty_string(t.ur["annots"]) {
													out += " /Annots[" + t.ur["annots"] + "]"
								}
								if !empty_string(t.ur["ef"]) {
													out += " /EF[" + t.ur["ef"] + "]"
								}
								if !empty_string(t.ur["formex"]) {
													out += " /FormEX[" + t.ur["formex"] + "]"
								}
				}
				out += " >>"
				// close TransformParams
				// optional digest data (values must be calculated and replaced later)
				// $out .= ' /Data ********** 0 R';
				// $out .= ' /DigestMethod/MD5';
				// $out .= ' /DigestLocation[********** 34]';
				// $out .= ' /DigestValue<********************************>';
				out += " >>"
				out += " ]"
				// end of reference
	}

	if t.signature_data["info"]["Name"] != nil && !empty_string(t.signature_data["info"]["Name"]) {
				out += " /Name " + t._textstring(t.signature_data["info"]["Name"], sigobjid)
	}

	if t.signature_data["info"]["Location"] != nil && !empty_string(t.signature_data["info"]["Location"]) {
				out += " /Location " + t._textstring(t.signature_data["info"]["Location"], sigobjid)
	}

	if t.signature_data["info"]["Reason"] != nil && !empty_string(t.signature_data["info"]["Reason"]) {
				out += " /Reason " + t._textstring(t.signature_data["info"]["Reason"], sigobjid)
	}

	if t.signature_data["info"]["ContactInfo"] != nil && !empty_string(t.signature_data["info"]["ContactInfo"]) {
				out += " /ContactInfo " + t._textstring(t.signature_data["info"]["ContactInfo"], sigobjid)
	}

	out += " /M " + t._datestring(sigobjid, t.doc_modification_timestamp)
	out += " >>"
	out += "\n" + "endobj"
	t._out(out)
}

func (t *TCPDF) SetUserRights(enable bool, document string, annots string, form string, signature string, ef string, formex string) {
		enable = true
	document = "/FullSave"
	annots = "/Create/Delete/Modify/Copy/Import/Export"
	form = "/Add/Delete/FillIn/Import/Export/SubmitStandalone/SpawnTemplate"
	signature = "/Modify"
	ef = "/Create/Delete/Modify/Import"
	formex = ""
	t.ur["enabled"] = enable
	t.ur["document"] = document
	t.ur["annots"] = annots
	t.ur["form"] = form
	t.ur["signature"] = signature
	t.ur["ef"] = ef
	t.ur["formex"] = formex
	if !t.sign {
				t.SetSignature("", "", "", "", 0, []interface{}{
				})
	}

}

func (t *TCPDF) SetSignature(signing_cert interface{}, private_key interface{}, private_key_password string, extracerts string, cert_type float64, info interface{}, approval string) {
		signing_cert = ""
	private_key = ""
	private_key_password = ""
	extracerts = ""
	cert_type = 2
	info = []any{}
	approval = ""
	// to create self-signed signature: openssl req -x509 -nodes -days 365000 -newkey rsa:1024 -keyout tcpdf.crt -out tcpdf.crt

	// to export crt to p12: openssl pkcs12 -export -in tcpdf.crt -out tcpdf.p12

	// to convert pfx certificate to pem: openssl

	// OpenSSL> pkcs12 -in <cert.pfx> -out <cert.crt> -nodes

	t.sign = true
	t.n++
	t.sig_obj_id = t.n
	// signature widget

	t.n++
	// signature object ($this->sig_obj_id + 1)

	t.signature_data = []interface{}{
	}
	if len(signing_cert) == 0 {
				t.Error("Please provide a certificate file and password!")
	}

	if len(private_key) == 0 {
				private_key = signing_cert
	}

	t.signature_data["signcert"] = signing_cert
	t.signature_data["privkey"] = private_key
	t.signature_data["password"] = private_key_password
	t.signature_data["extracerts"] = extracerts
	t.signature_data["cert_type"] = cert_type
	t.signature_data["info"] = info
	t.signature_data["approval"] = approval
}

func (t *TCPDF) SetSignatureAppearance(x float64, y float64, w float64, h float64, page float64, name string) {
		x = 0
	y = 0
	w = 0
	h = 0
	page = -1
	name = ""
	t.signature_appearance = t.getSignatureAppearanceArray(x, y, w, h, page, name)
}

func (t *TCPDF) AddEmptySignatureAppearance(x float64, y float64, w float64, h float64, page float64, name string) {
		x = 0
	y = 0
	w = 0
	h = 0
	page = -1
	name = ""
	t.n++
	empty_signature_appearance = append(empty_signature_appearance, map[string]float64{
		"objid": t.n,
	} + t.getSignatureAppearanceArray(x, y, w, h, page, name)...)
}

func (t *TCPDF) getSignatureAppearanceArray(x float64, y float64, w float64, h float64, page float64, name string) interface{} {
		x = 0
	y = 0
	w = 0
	h = 0
	page = -1
	name = ""
	sigapp := []interface{}{
	}
	if page < 1 || page > t.numpages {
				sigapp["page"] = t.page
	} else {
				sigapp["page"] = IntVal(page)
	}

	if Empty(name) {
				sigapp["name"] = "Signature"
	} else {
				sigapp["name"] = name
	}

	a := x * t.k
	b := t.pagedim[sigapp["page"]]["h"] - y + h * t.k
	c := w * t.k
	d := h * t.k
	sigapp["rect"] = fmt.Sprintf("%f %f %f %f", a, b, a + c, b + d)
	return sigapp
}

func (t *TCPDF) SetTimeStamp(tsa_host string, tsa_username string, tsa_password string, tsa_cert string) {
		tsa_host = ""
	tsa_username = ""
	tsa_password = ""
	tsa_cert = ""
	t.tsa_data = []interface{}{
	}
	if !function_exists("curl_init") {
				t.Error("Please enable cURL PHP extension!")
	}

	if len(tsa_host) == 0 {
				t.Error("Please specify the host of Time Stamping Authority (TSA)!")
	}

	t.tsa_data["tsa_host"] = tsa_host
	if is_file(tsa_username) {
				t.tsa_data["tsa_auth"] = tsa_username
	} else {
				t.tsa_data["tsa_username"] = tsa_username
	}

	t.tsa_data["tsa_password"] = tsa_password
	t.tsa_data["tsa_cert"] = tsa_cert
	t.tsa_timestamp = true
}

func (t *TCPDF) applyTSA(signature string) string {
		if !t.tsa_timestamp {
				return signature
	}

	// @TODO: implement this feature

	return signature
}

func (t *TCPDF) StartPageGroup(page float64) {
		page = null
	if Empty(page) {
				page = t.page + 1
	}

	t.newpagegroup[page] = sizeof(t.newpagegroup) + 1
}

func (t *TCPDF) SetStartingPageNumber(num float64) {
		num = 1
	t.starting_page_number = max(0, IntVal(num))
}

func (t *TCPDF) GetAliasRightShift() string {
		var wdiff float64
	// calculate aproximatively the ratio between widths of aliases and replacements.

	ref := "{" + alias_right_shift + "}{" + alias_tot_pages + "}{" + alias_num_page + "}"
	rep := str_repeat(" ", t.GetNumChars(ref))
	wrep := t.GetStringWidth(rep)
	if wrep > 0 {
				wdiff = max(1, t.GetStringWidth(ref) / wrep)
	} else {
				wdiff = 1
	}

	sdiff := fmt.Sprintf("%f", wdiff)
	alias := alias_right_shift + sdiff + "}"
	if t.IsUnicodeFont() {
				alias = "{" + alias
	}

	return alias
}

func (t *TCPDF) GetAliasNbPages() string {
		if t.IsUnicodeFont() {
				return "{" + alias_tot_pages + "}"
	}

	return alias_tot_pages
}

func (t *TCPDF) GetAliasNumPage() string {
		if t.IsUnicodeFont() {
				return "{" + alias_num_page + "}"
	}

	return alias_num_page
}

func (t *TCPDF) GetPageGroupAlias() string {
		if t.IsUnicodeFont() {
				return "{" + alias_group_tot_pages + "}"
	}

	return alias_group_tot_pages
}

func (t *TCPDF) GetPageNumGroupAlias() string {
		if t.IsUnicodeFont() {
				return "{" + alias_group_num_page + "}"
	}

	return alias_group_num_page
}

func (t *TCPDF) GetGroupPageNo() float64 {
		return t.pagegroups[t.currpagegroup]
}

func (t *TCPDF) GetGroupPageNoFormatted() {
		return formatPageNumber(t.GetGroupPageNo())
}

func (t *TCPDF) PageNoFormatted() {
		return formatPageNumber(t.PageNo())
}

func (t *TCPDF) _putocg() {
		var out string
	if Empty(t.pdflayers) {
				return
	}

	for key, layer := range t.pdflayers {
		t.pdflayers[key]["objid"] = t._newobj()
		out = "<< /Type /OCG"
		out += " /Name " + t._textstring(layer["name"], t.pdflayers[key]["objid"])
		out += " /Usage <<"
		if layer["print"] != nil && layer["print"] != NULL {
						out += " /Print <</PrintState /" + ternary(layer["print"],"ON","OFF") + ">>"
		}

		out += " /View <</ViewState /" + ternary(layer["view"],"ON","OFF") + ">>"
		out += " >> >>"
		out += "\n" + "endobj"
		t._out(out)
	}

}

func (t *TCPDF) StartLayer(name string, print bool, view bool, lock bool) {
		name = ""
	print = true
	view = true
	lock = true
	if t.state != 2 {
				return
	}

	layer := fmt.Sprintf("LYR%03d", len(t.pdflayers) + 1)
	if Empty(name) {
				name = layer
	} else {
				name = preg_replace("/[^a-zA-Z0-9_\-]/", "", name)
	}

	pdflayers = append(pdflayers, map[string]interface{}{
		"layer": layer,
		"name": name,
		"print": print,
		"view": view,
		"lock": lock,
	}...)
	t.openMarkedContent = true
	t._out("/OC /" + layer + " BDC")
}

func (t *TCPDF) EndLayer() {
		if t.state != 2 {
				return
	}

	if t.openMarkedContent {
				// close existing open marked-content layer
				t._out("EMC")
				t.openMarkedContent = false
	}

}

func (t *TCPDF) SetVisibility(v string) {
		if t.state != 2 {
				return
	}

	t.EndLayer()
	switch v {
	case "print":
		{
		t.StartLayer("Print", true, false)
		break
		}
	case "view":
	case "screen":
		{
		t.StartLayer("View", false, true)
		break
		}
	case "all":
		{
		t._out("")
		break
		}
	default:
	}

}

func (t *TCPDF) addExtGState(parms interface{}) interface{} {
		if t.pdfa_mode && t.pdfa_version < 2 || t.state != 2 {
				// transparency is not allowed in PDF/A-1 mode
				return
	}

	// check if this ExtGState already exist

	for i, ext := range t.extgstates {
		if ext["parms"] == parms {
						if t.inxobj {
											// we are inside an XObject template
											t.xobjects[t.xobjid]["extgstates"][i] = ext
						}
						// return reference to existing ExtGState
						return i
		}

	}

	n := len(t.extgstates) + 1
	t.extgstates[n] = map[string]interface{}{
		"parms": parms,
	}
	if t.inxobj {
				// we are inside an XObject template
				t.xobjects[t.xobjid]["extgstates"][n] = t.extgstates[n]
	}

	return n
}

func (t *TCPDF) setExtGState(gs float64) {
		if t.pdfa_mode && t.pdfa_version < 2 || t.state != 2 {
				// transparency is not allowed in PDF/A-1 mode
				return
	}

	t._out(fmt.Sprintf("/GS%d gs", gs))
}

func (t *TCPDF) _putextgstates() {
		var v string
	var out string
	for i, ext := range t.extgstates {
		t.extgstates[i]["n"] = t._newobj()
		out = "<< /Type /ExtGState"
		for k, v := range ext["parms"] {
			if is_float(v) {
								v = fmt.Sprintf("%f", v)
			} else if v == true {
								v = "true"
			} else if v == false {
								v = "false"
			}

			out += " /" + k + " " + v
		}

		out += " >>"
		out += "\n" + "endobj"
		t._out(out)
	}

}

func (t *TCPDF) SetOverprint(stroking bool, nonstroking bool, mode float64) {
		stroking = true
	nonstroking = null
	mode = 0
	if t.state != 2 {
				return
	}

	stroking = ternary(stroking,true,false)
	if empty_string(nonstroking) {
				// default value if not set
				nonstroking = stroking
	} else {
				nonstroking = ternary(nonstroking,true,false)
	}

	if mode != 0 && mode != 1 {
				mode = 0
	}

	t.overprint = map[string]interface{}{
		"OP": stroking,
		"op": nonstroking,
		"OPM": mode,
	}
	gs := t.addExtGState(t.overprint)
	t.setExtGState(gs)
}

func (t *TCPDF) GetOverprint() map[string]interface{} {
		return t.overprint
}

func (t *TCPDF) SetAlpha(stroking float64, bm string, nonstroking float64, ais bool) {
		stroking = 1
	bm = "Normal"
	nonstroking = null
	ais = false
	if t.pdfa_mode && t.pdfa_version < 2 {
				// transparency is not allowed in PDF/A-1 mode
				return
	}

	stroking = FloatVal(stroking)
	if empty_string(nonstroking) {
				// default value if not set
				nonstroking = stroking
	} else {
				nonstroking = FloatVal(nonstroking)
	}

	if bm[0] == "/" {
				// remove trailing slash
				bm = Substr(&ParamsSubstr{s: bm, start: 1})
	}

	if !slices.Contains([]string{
		"Normal",
		"Multiply",
		"Screen",
		"Overlay",
		"Darken",
		"Lighten",
		"ColorDodge",
		"ColorBurn",
		"HardLight",
		"SoftLight",
		"Difference",
		"Exclusion",
		"Hue",
		"Saturation",
		"Color",
		"Luminosity",
	}, bm) {
				bm = "Normal"
	}

	ais = ternary(ais,true,false)
	t.alpha = map[string]interface{}{
		"CA": stroking,
		"ca": nonstroking,
		"BM": "/" + bm,
		"AIS": ais,
	}
	gs := t.addExtGState(t.alpha)
	t.setExtGState(gs)
}

func (t *TCPDF) GetAlpha() map[string]interface{} {
		return t.alpha
}

func (t *TCPDF) SetJPEGQuality(quality float64) {
		if quality < 1 || quality > 100 {
				quality = 75
	}

	t.jpeg_quality = IntVal(quality)
}

func (t *TCPDF) SetDefaultTableColumns(cols float64) {
		cols = 4
	t.default_table_columns = IntVal(cols)
}

func (t *TCPDF) SetCellHeightRatio(h float64) {
		t.cell_height_ratio = h
}

func (t *TCPDF) GetCellHeightRatio() float64 {
		return t.cell_height_ratio
}

func (t *TCPDF) SetPDFVersion(version string) {
		version = "1.7"
	if t.pdfa_mode && t.pdfa_version == 1 {
				// PDF/A-1 mode
				t.pDFVersion = "1.4"
	} else if t.pdfa_mode && t.pdfa_version >= 2 {
				// PDF/A-2 mode
				t.pDFVersion = "1.7"
	} else {
				t.pDFVersion = version
	}

}

func (t *TCPDF) SetViewerPreferences(preferences interface{}) {
		t.viewer_preferences = preferences
}

func (t *TCPDF) ColorRegistrationBar(x float64, y float64, w float64, h float64, transition bool, vertical bool, colors string, R interface{}, G interface{}, B interface{}, C interface{}, M interface{}, Y interface{}, K' interface{}) {
		var col_a []float64
	var yd float64
	var hb float64
	var spot_colors string
	var col string
	var col_b []float64
	var xd float64
	var wb float64
	var coords []float64
	transition = true
	vertical = false
	colors = "A
	if strings.Index(colors, "ALLSPOT") != false {
				// expand spot colors
				spot_colors = ""
				for spot_color_name, v := range t.spot_colors {
					spot_colors += "," + spot_color_name
				}
				if !Empty(spot_colors) {
								spot_colors = Substr(&ParamsSubstr{s: spot_colors, start: 1})
								colors = strings.ReplaceAll(colors, "ALLSPOT", spot_colors)
				} else {
								colors = strings.ReplaceAll(colors, "ALLSPOT", "NONE")
				}
	}

	bars := strings.Split(",", colors)
	numbars := len(bars)
	// number of bars to print

	if numbars <= 0 {
				return
	}

	// set bar measures

	if vertical {
				coords = []float64{
					0,
					0,
					0,
					1,
				}
				wb = w / numbars
				// bar width
				hb = h
				// bar height
				xd = wb
				// delta x
				yd = 0
				// delta y
	} else {
				coords = []float64{
					1,
					0,
					0,
					0,
				}
				wb = w
				// bar width
				hb = h / numbars
				// bar height
				xd = 0
				// delta x
				yd = hb
				// delta y
	}

	xb := x
	yb := y
	for _, col := range bars {
		switch col {
		case "A":
			{
			// BLACK (GRAYSCALE)

			col_a = []float64{
				255,
			}
			col_b = []float64{
				0,
			}
			break
			}
		case "W":
			{
			// WHITE (GRAYSCALE)

			col_a = []float64{
				0,
			}
			col_b = []float64{
				255,
			}
			break
			}
		case "R":
			{
			// RED (RGB)

			col_a = []float64{
				255,
				255,
				255,
			}
			col_b = []float64{
				255,
				0,
				0,
			}
			break
			}
		case "G":
			{
			// GREEN (RGB)

			col_a = []float64{
				255,
				255,
				255,
			}
			col_b = []float64{
				0,
				255,
				0,
			}
			break
			}
		case "B":
			{
			// BLUE (RGB)

			col_a = []float64{
				255,
				255,
				255,
			}
			col_b = []float64{
				0,
				0,
				255,
			}
			break
			}
		case "C":
			{
			// CYAN (CMYK)

			col_a = []float64{
				0,
				0,
				0,
				0,
			}
			col_b = []float64{
				100,
				0,
				0,
				0,
			}
			break
			}
		case "M":
			{
			// MAGENTA (CMYK)

			col_a = []float64{
				0,
				0,
				0,
				0,
			}
			col_b = []float64{
				0,
				100,
				0,
				0,
			}
			break
			}
		case "Y":
			{
			// YELLOW (CMYK)

			col_a = []float64{
				0,
				0,
				0,
				0,
			}
			col_b = []float64{
				0,
				0,
				100,
				0,
			}
			break
			}
		case "K":
			{
			// KEY - BLACK (CMYK)

			col_a = []float64{
				0,
				0,
				0,
				0,
			}
			col_b = []float64{
				0,
				0,
				0,
				100,
			}
			break
			}
		case "RGB":
			{
			// BLACK REGISTRATION (RGB)

			col_a = []float64{
				255,
				255,
				255,
			}
			col_b = []float64{
				0,
				0,
				0,
			}
			break
			}
		case "CMYK":
			{
			// BLACK REGISTRATION (CMYK)

			col_a = []float64{
				0,
				0,
				0,
				0,
			}
			col_b = []float64{
				100,
				100,
				100,
				100,
			}
			break
			}
		case "ALL":
			{
			// SPOT COLOR REGISTRATION

			col_a = []interface{}{
				0,
				0,
				0,
				0,
				"None",
			}
			col_b = []interface{}{
				100,
				100,
				100,
				100,
				"All",
			}
			break
			}
		case "NONE":
			{
			// SKIP THIS COLOR

			col_a = []interface{}{
				0,
				0,
				0,
				0,
				"None",
			}
			col_b = []interface{}{
				0,
				0,
				0,
				0,
				"None",
			}
			break
			}
		default:
		}

		if col != "NONE" {
						if transition {
											// color gradient
											t.LinearGradient(xb, yb, wb, hb, col_a, col_b, coords)
						} else {
											t.SetFillColorArray(col_b)
											// colored rectangle
											t.Rect(xb, yb, wb, hb, "F", []interface{}{
											})
						}
						xb += xd
						yb += yd
		}

	}

}

func (t *TCPDF) CropMark(x float64, y float64, w float64, h float64, _type interface{}, R interface{}, B interface{}, L' interface{}, color interface{}) {
		var y1 float64
	var x1 float64
	var y2 float64
	var x2 float64
	_type = "T
	color = []any{100,100,100,100,"All"}
	t.SetLineStyle(map[string]interface{}{
		"width": 0.5 / t.k,
		"cap": "butt",
		"join": "miter",
		"dash": 0,
		"color": color,
	})
	_type = strings.ToUpper(_type)
	_type = preg_replace("/[^A-Z\-\,]*/", "", _type)
	// split type in single components

	_type = strings.ReplaceAll(_type, "-", ",")
	_type = strings.ReplaceAll(_type, "TL", "T,L")
	_type = strings.ReplaceAll(_type, "TR", "T,R")
	_type = strings.ReplaceAll(_type, "BL", "F,L")
	_type = strings.ReplaceAll(_type, "BR", "F,R")
	_type = strings.ReplaceAll(_type, "A", "T,L")
	_type = strings.ReplaceAll(_type, "B", "T,R")
	_type = strings.ReplaceAll(_type, "T,RO", "BO")
	_type = strings.ReplaceAll(_type, "C", "F,L")
	_type = strings.ReplaceAll(_type, "D", "F,R")
	crops := strings.Split(",", strings.ToUpper(_type))
	// remove duplicates

	crops = array_unique(crops)
	dw := w / 4
	// horizontal space to leave before the intersection point

	dh := h / 4
	// vertical space to leave before the intersection point

	for _, crop := range crops {
		switch crop {
		case "T":
		case "TOP":
			{
			x1 = x
			y1 = y - h
			x2 = x
			y2 = y - dh
			break
			}
		case "F":
		case "BOTTOM":
			{
			x1 = x
			y1 = y + dh
			x2 = x
			y2 = y + h
			break
			}
		case "L":
		case "LEFT":
			{
			x1 = x - w
			y1 = y
			x2 = x - dw
			y2 = y
			break
			}
		case "R":
		case "RIGHT":
			{
			x1 = x + dw
			y1 = y
			x2 = x + w
			y2 = y
			break
			}
		}

		t.Line(x1, y1, x2, y2)
	}

}

func (t *TCPDF) RegistrationMark(x float64, y float64, r float64, double bool, cola interface{}, colb interface{}) {
		var ri float64
	double = false
	cola = []any{100,100,100,100,"All"}
	colb = []any{0,0,0,0,"None"}
	line_style := map[string]interface{}{
		"width": max(0.5 / t.k, r / 30),
		,,
		=>,
		,,
		=>,
		,,
		=>,
		,,
		=>,
	}
	t.SetFillColorArray(cola)
	t.PieSector(x, y, r, 90, 180, "F")
	t.PieSector(x, y, r, 270, 360, "F")
	t.Circle(x, y, r, 0, 360, "C", line_style, []interface{}{
	}, 8)
	if double {
				ri = r * 0.5
				t.SetFillColorArray(colb)
				t.PieSector(x, y, ri, 90, 180, "F")
				t.PieSector(x, y, ri, 270, 360, "F")
				t.SetFillColorArray(cola)
				t.PieSector(x, y, ri, 0, 90, "F")
				t.PieSector(x, y, ri, 180, 270, "F")
				t.Circle(x, y, ri, 0, 360, "C", line_style, []interface{}{
				}, 8)
	}

}

func (t *TCPDF) RegistrationMarkCMYK(x float64, y float64, r float64) {
		// line width

	lw := max(0.5 / t.k, r / 8)
	// internal radius

	ri := r * 0.6
	// external radius

	re := r * 1.3
	// Cyan

	t.SetFillColorArray([]float64{
		100,
		0,
		0,
		0,
	})
	t.PieSector(x, y, ri, 270, 360, "F")
	// Magenta

	t.SetFillColorArray([]float64{
		0,
		100,
		0,
		0,
	})
	t.PieSector(x, y, ri, 0, 90, "F")
	// Yellow

	t.SetFillColorArray([]float64{
		0,
		0,
		100,
		0,
	})
	t.PieSector(x, y, ri, 90, 180, "F")
	// Key - black

	t.SetFillColorArray([]float64{
		0,
		0,
		0,
		100,
	})
	t.PieSector(x, y, ri, 180, 270, "F")
	// registration color

	line_style := map[string]interface{}{
		"width": lw,
		"cap": "butt",
		"join": "miter",
		"dash": 0,
		"color": []interface{}{
			100,
			100,
			100,
			100,
			"All",
		},
	}
	t.SetFillColorArray([]interface{}{
		100,
		100,
		100,
		100,
		"All",
	})
	// external circle

	t.Circle(x, y, r, 0, 360, "C", line_style, []interface{}{
	}, 8)
	// cross lines

	t.Line(x, y - re, x, y - ri)
	t.Line(x, y + ri, x, y + re)
	t.Line(x - re, y, x - ri, y)
	t.Line(x + ri, y, x + re, y)
}

func (t *TCPDF) LinearGradient(x float64, y float64, w float64, h float64, col1 interface{}, col2 interface{}, coords interface{}) {
		col1 = []any{}
	col2 = []any{}
	coords = []float64{0,0,1,0}
	t.clip(x, y, w, h)
	t.Gradient(2, coords, []map[string]interface{}{
		map[string]interface{}{
			"color": col1,
			"offset": 0,
			"exponent": 1,
		},
		map[string]interface{}{
			"color": col2,
			"offset": 1,
			"exponent": 1,
		},
	}, []interface{}{
	}, false)
}

func (t *TCPDF) RadialGradient(x float64, y float64, w float64, h float64, col1 interface{}, col2 interface{}, coords interface{}) {
		col1 = []any{}
	col2 = []any{}
	coords = []float64{0.5,0.5,0.5,0.5,1}
	t.clip(x, y, w, h)
	t.Gradient(3, coords, []map[string]interface{}{
		map[string]interface{}{
			"color": col1,
			"offset": 0,
			"exponent": 1,
		},
		map[string]interface{}{
			"color": col2,
			"offset": 1,
			"exponent": 1,
		},
	}, []interface{}{
	}, false)
}

func (t *TCPDF) CoonsPatchMesh(x float64, y float64, w float64, h float64, col1 interface{}, col2 interface{}, col3 interface{}, col4 interface{}, coords interface{}, coords_min interface{}, coords_max interface{}, antialias bool) {
		var count_points interface{}
	var patch_array float64
	var count_cols interface{}
	var j float64
	col1 = []any{}
	col2 = []any{}
	col3 = []any{}
	col4 = []any{}
	coords = []float64{0.00,0.0,0.33,0.00,0.67,0.00,1.00,0.00,1.00,0.33,1.00,0.67,1.00,1.00,0.67,1.00,0.33,1.00,0.00,1.00,0.00,0.67,0.00,0.33}
	coords_min = 0
	coords_max = 1
	antialias = false
	if t.pdfa_mode && t.pdfa_version < 2 || t.state != 2 {
				return
	}

	t.clip(x, y, w, h)
	n := len(t.gradients) + 1
	t.gradients[n] = []interface{}{
	}
	t.gradients[n]["type"] = 6
	// coons patch mesh

	t.gradients[n]["coords"] = []interface{}{
	}
	t.gradients[n]["antialias"] = antialias
	t.gradients[n]["colors"] = []interface{}{
	}
	t.gradients[n]["transparency"] = false
	// check the coords array if it is the simple array or the multi patch array

	if !coords[0]["f"] != nil {
				// simple array -> convert to multi patch array
				if !col1[1] != nil {
								col1[1] = col1[2] = col1[0]
				}
				if !col2[1] != nil {
								col2[1] = col2[2] = col2[0]
				}
				if !col3[1] != nil {
								col3[1] = col3[2] = col3[0]
				}
				if !col4[1] != nil {
								col4[1] = col4[2] = col4[0]
				}
				patch_array[0]["f"] = 0
				patch_array[0]["points"] = coords
				patch_array[0]["colors"][0]["r"] = col1[0]
				patch_array[0]["colors"][0]["g"] = col1[1]
				patch_array[0]["colors"][0]["b"] = col1[2]
				patch_array[0]["colors"][1]["r"] = col2[0]
				patch_array[0]["colors"][1]["g"] = col2[1]
				patch_array[0]["colors"][1]["b"] = col2[2]
				patch_array[0]["colors"][2]["r"] = col3[0]
				patch_array[0]["colors"][2]["g"] = col3[1]
				patch_array[0]["colors"][2]["b"] = col3[2]
				patch_array[0]["colors"][3]["r"] = col4[0]
				patch_array[0]["colors"][3]["g"] = col4[1]
				patch_array[0]["colors"][3]["b"] = col4[2]
	} else {
				// multi patch array
				patch_array = coords
	}

	bpcd := 65535
	// 16 bits per coordinate

	// build the data stream

	t.gradients[n]["stream"] = ""
	count_patch := len(patch_array)
	for i := 0;i < count_patch;i++ {
		t.gradients[n]["stream"] += Chr(patch_array[i]["f"])
		// start with the edge flag as 8 bit

		count_points = len(patch_array[i]["points"])
		for j = 0;j < count_points;j++ {
			// each point as 16 bit

			patch_array[i]["points"][j] = patch_array[i]["points"][j] - coords_min / coords_max - coords_min * bpcd
			if patch_array[i]["points"][j] < 0 {
								patch_array[i]["points"][j] = 0
			}

			if patch_array[i]["points"][j] > bpcd {
								patch_array[i]["points"][j] = bpcd
			}

			t.gradients[n]["stream"] += Chr(float64(floor(patch_array[i]["points"][j] / 256)))
			t.gradients[n]["stream"] += Chr(float64(floor(IntVal(patch_array[i]["points"][j]) % 256)))
		}
		count_cols = len(patch_array[i]["colors"])
		for j = 0;j < count_cols;j++ {
			// each color component as 8 bit

			t.gradients[n]["stream"] += Chr(patch_array[i]["colors"][j]["r"])
			t.gradients[n]["stream"] += Chr(patch_array[i]["colors"][j]["g"])
			t.gradients[n]["stream"] += Chr(patch_array[i]["colors"][j]["b"])
		}
	}
	// paint the gradient

	t._out("/Sh" + n + " sh")
	// restore previous Graphic State

	t._outRestoreGraphicsState()
	if t.inxobj {
				// we are inside an XObject template
				t.xobjects[t.xobjid]["gradients"][n] = t.gradients[n]
	}

}

func (t *TCPDF) clip(x float64, y float64, w float64, h float64) {
		if t.state != 2 {
				return
	}

	if t.rtl {
				x = t.w - x - w
	}

	// save current Graphic State

	s := "q"
	// set clipping area

	s += fmt.Sprintf(" %f %f %f %f re W n", x * t.k, t.h - y * t.k, w * t.k, -h * t.k)
	// set up transformation matrix for gradient

	s += fmt.Sprintf(" %f 0 0 %f %f %f cm", w * t.k, h * t.k, x * t.k, t.h - y + h * t.k)
	t._out(s)
}

func (t *TCPDF) Gradient(_type interface{}, coords interface{}, stops interface{}, background interface{}, antialias bool) {
		var color interface{}
	var offsetstep float64
	background = []any{}
	antialias = false
	if t.pdfa_mode && t.pdfa_version < 2 || t.state != 2 {
				return
	}

	n := len(t.gradients) + 1
	t.gradients[n] = []interface{}{
	}
	t.gradients[n]["type"] = _type
	t.gradients[n]["coords"] = coords
	t.gradients[n]["antialias"] = antialias
	t.gradients[n]["colors"] = []interface{}{
	}
	t.gradients[n]["transparency"] = false
	// color space

	numcolspace := len(stops[0]["color"])
	bcolor := array_values(background)
	switch numcolspace {
	case 5:
		// SPOT

	case 4:
		{
		// CMYK

		t.gradients[n]["colspace"] = "DeviceCMYK"
		if !Empty(background) {
						t.gradients[n]["background"] = fmt.Sprintf("%f %f %f %f", bcolor[0] / 100, bcolor[1] / 100, bcolor[2] / 100, bcolor[3] / 100)
		}

		break
		}
	case 3:
		{
		// RGB

		t.gradients[n]["colspace"] = "DeviceRGB"
		if !Empty(background) {
						t.gradients[n]["background"] = fmt.Sprintf("%f %f %f", bcolor[0] / 255, bcolor[1] / 255, bcolor[2] / 255)
		}

		break
		}
	case 1:
		{
		// GRAY SCALE

		t.gradients[n]["colspace"] = "DeviceGray"
		if !Empty(background) {
						t.gradients[n]["background"] = fmt.Sprintf("%f", bcolor[0] / 255)
		}

		break
		}
	}

	num_stops := len(stops)
	last_stop_id := num_stops - 1
	for key, stop := range stops {
		t.gradients[n]["colors"][key] = []interface{}{
		}
		// offset represents a location along the gradient vector

		if stop["offset"] != nil {
						t.gradients[n]["colors"][key]["offset"] = stop["offset"]
		} else {
						if key == 0 {
											t.gradients[n]["colors"][key]["offset"] = 0
						} else if key == last_stop_id {
											t.gradients[n]["colors"][key]["offset"] = 1
						} else {
											offsetstep = 1 - t.gradients[n]["colors"][key - 1]["offset"] / num_stops - key
											t.gradients[n]["colors"][key]["offset"] = t.gradients[n]["colors"][key - 1]["offset"] + offsetstep
						}
		}

		if stop["opacity"] != nil {
						t.gradients[n]["colors"][key]["opacity"] = stop["opacity"]
						if !t.pdfa_mode && t.pdfa_version < 2 && stop["opacity"] < 1 {
											t.gradients[n]["transparency"] = true
						}
		} else {
						t.gradients[n]["colors"][key]["opacity"] = 1
		}

		// exponent for the exponential interpolation function

		if stop["exponent"] != nil {
						t.gradients[n]["colors"][key]["exponent"] = stop["exponent"]
		} else {
						t.gradients[n]["colors"][key]["exponent"] = 1
		}

		// set colors

		color = array_values(stop["color"])
		switch numcolspace {
		case 5:
			// SPOT

		case 4:
			{
			// CMYK

			t.gradients[n]["colors"][key]["color"] = fmt.Sprintf("%f %f %f %f", color[0] / 100, color[1] / 100, color[2] / 100, color[3] / 100)
			break
			}
		case 3:
			{
			// RGB

			t.gradients[n]["colors"][key]["color"] = fmt.Sprintf("%f %f %f", color[0] / 255, color[1] / 255, color[2] / 255)
			break
			}
		case 1:
			{
			// GRAY SCALE

			t.gradients[n]["colors"][key]["color"] = fmt.Sprintf("%f", color[0] / 255)
			break
			}
		}

	}

	if t.gradients[n]["transparency"] {
				// paint luminosity gradient
				t._out("/TGS" + n + " gs")
	}

	// paint the gradient

	t._out("/Sh" + n + " sh")
	// restore previous Graphic State

	t._outRestoreGraphicsState()
	if t.inxobj {
				// we are inside an XObject template
				t.xobjects[t.xobjid]["gradients"][n] = t.gradients[n]
	}

}

func (t *TCPDF) _putshaders() {
		var stream string
	var out string
	var oid interface{}
	var ft interface{}
	var fc interface{}
	var num_cols float64
	var i float64
	var bounds string
	var rect interface{}
	var idgs string
	var shading_transparency interface{}
	var lastcols float64
	var filter string
	var encode string
	var functions string
	if t.pdfa_mode && t.pdfa_version < 2 {
				return
	}

	idt := len(t.gradients)
	// index for transparency gradients

	for id, grad := range t.gradients {
		if grad["type"] == 2 || grad["type"] == 3 {
						fc = t._newobj()
						out = "<<"
						out += " /FunctionType 3"
						out += " /Domain [0 1]"
						functions = ""
						bounds = ""
						encode = ""
						i = 1
						num_cols = len(grad["colors"])
						lastcols = num_cols - 1
						for i = 1;i < num_cols;i++ {
							functions += fc + i + " 0 R "
							if i < lastcols {
													bounds += fmt.Sprintf("%f ", grad["colors"][i]["offset"])
							}
							encode += "0 1 "
						}
						out += " /Functions [" + strings.TrimSpace(functions) + "]"
						out += " /Bounds [" + strings.TrimSpace(bounds) + "]"
						out += " /Encode [" + strings.TrimSpace(encode) + "]"
						out += " >>"
						out += "\n" + "endobj"
						t._out(out)
						for i = 1;i < num_cols;i++ {
							t._newobj()
							out = "<<"
							out += " /FunctionType 2"
							out += " /Domain [0 1]"
							out += " /C0 [" + grad["colors"][i - 1]["color"] + "]"
							out += " /C1 [" + grad["colors"][i]["color"] + "]"
							out += " /N " + grad["colors"][i]["exponent"]
							out += " >>"
							out += "\n" + "endobj"
							t._out(out)
						}
						// set transparency functions
						if grad["transparency"] {
											ft = t._newobj()
											out = "<<"
											out += " /FunctionType 3"
											out += " /Domain [0 1]"
											functions = ""
											i = 1
											num_cols = len(grad["colors"])
											for i = 1;i < num_cols;i++ {
												functions += ft + i + " 0 R "
											}
											out += " /Functions [" + strings.TrimSpace(functions) + "]"
											out += " /Bounds [" + strings.TrimSpace(bounds) + "]"
											out += " /Encode [" + strings.TrimSpace(encode) + "]"
											out += " >>"
											out += "\n" + "endobj"
											t._out(out)
											for i = 1;i < num_cols;i++ {
												t._newobj()
												out = "<<"
												out += " /FunctionType 2"
												out += " /Domain [0 1]"
												out += " /C0 [" + grad["colors"][i - 1]["opacity"] + "]"
												out += " /C1 [" + grad["colors"][i]["opacity"] + "]"
												out += " /N " + grad["colors"][i]["exponent"]
												out += " >>"
												out += "\n" + "endobj"
												t._out(out)
											}
						}
		}

		// set shading object

		t._newobj()
		out = "<< /ShadingType " + grad["type"]
		if grad["colspace"] != nil {
						out += " /ColorSpace /" + grad["colspace"]
		} else {
						out += " /ColorSpace /DeviceRGB"
		}

		if grad["background"] != nil && !Empty(grad["background"]) {
						out += " /Background [" + grad["background"] + "]"
		}

		if grad["antialias"] != nil && grad["antialias"] == true {
						out += " /AntiAlias true"
		}

		if grad["type"] == 2 {
						out += " " + fmt.Sprintf("/Coords [%f %f %f %f]", grad["coords"][0], grad["coords"][1], grad["coords"][2], grad["coords"][3])
						out += " /Domain [0 1]"
						out += " /Function " + fc + " 0 R"
						out += " /Extend [true true]"
						out += " >>"
		} else if grad["type"] == 3 {
						// x0, y0, r0, x1, y1, r1
						// at this this time radius of inner circle is 0
						out += " " + fmt.Sprintf("/Coords [%f %f 0 %f %f %f]", grad["coords"][0], grad["coords"][1], grad["coords"][2], grad["coords"][3], grad["coords"][4])
						out += " /Domain [0 1]"
						out += " /Function " + fc + " 0 R"
						out += " /Extend [true true]"
						out += " >>"
		} else if grad["type"] == 6 {
						out += " /BitsPerCoordinate 16"
						out += " /BitsPerComponent 8"
						out += " /Decode[0 1 0 1 0 1 0 1 0 1]"
						out += " /BitsPerFlag 8"
						stream = t._getrawstream(grad["stream"])
						out += " /Length " + len(stream)
						out += " >>"
						out += " stream" + "\n" + stream + "\n" + "endstream"
		}

		out += "\n" + "endobj"
		t._out(out)
		if grad["transparency"] {
						shading_transparency = preg_replace("/\/ColorSpace \/[^\s]+/si", "/ColorSpace /DeviceGray", out)
						shading_transparency = preg_replace("/\/Function [0-9]+ /si", "/Function " + ft + " ", shading_transparency)
		}

		t.gradients[id]["id"] = t.n
		// set pattern object

		t._newobj()
		out = "<< /Type /Pattern /PatternType 2"
		out += " /Shading " + t.gradients[id]["id"] + " 0 R"
		out += " >>"
		out += "\n" + "endobj"
		t._out(out)
		t.gradients[id]["pattern"] = t.n
		// set shading and pattern for transparency mask

		if grad["transparency"] {
						// luminosity pattern
						idgs = id + idt
						t._newobj()
						t._out(shading_transparency)
						t.gradients[idgs]["id"] = t.n
						t._newobj()
						out = "<< /Type /Pattern /PatternType 2"
						out += " /Shading " + t.gradients[idgs]["id"] + " 0 R"
						out += " >>"
						out += "\n" + "endobj"
						t._out(out)
						t.gradients[idgs]["pattern"] = t.n
						// luminosity XObject
						oid = t._newobj()
						t.xobjects["LX" + oid] = map[string]interface{}{
							"n": oid,
						}
						filter = ""
						stream = "q /a0 gs /Pattern cs /p" + idgs + " scn 0 0 " + t.wPt + " " + t.hPt + " re f Q"
						if t.compress {
											filter = " /Filter /FlateDecode"
											stream = gzcompress(stream)
						}
						stream = t._getrawstream(stream)
						out = "<< /Type /XObject /Subtype /Form /FormType 1" + filter
						out += " /Length " + len(stream)
						rect = fmt.Sprintf("%f %f", t.wPt, t.hPt)
						out += " /BBox [0 0 " + rect + "]"
						out += " /Group << /Type /Group /S /Transparency /CS /DeviceGray >>"
						out += " /Resources <<"
						out += " /ExtGState << /a0 << /ca 1 /CA 1 >> >>"
						out += " /Pattern << /p" + idgs + " " + t.gradients[idgs]["pattern"] + " 0 R >>"
						out += " >>"
						out += " >> "
						out += " stream" + "\n" + stream + "\n" + "endstream"
						out += "\n" + "endobj"
						t._out(out)
						// SMask
						t._newobj()
						out = "<< /Type /Mask /S /Luminosity /G " + t.n - 1 + " 0 R >>" + "\n" + "endobj"
						t._out(out)
						// ExtGState
						t._newobj()
						out = "<< /Type /ExtGState /SMask " + t.n - 1 + " 0 R /AIS false >>" + "\n" + "endobj"
						t._out(out)
						extgstates = append(extgstates, map[string]interface{}{
							"n": t.n,
							"name": "TGS" + id,
						}...)
		}

	}

}

func (t *TCPDF) PieSector(xc float64, yc float64, r float64, a float64, b float64, style string, cw float64, o float64) {
		style = "FD"
	cw = true
	o = 90
	t.PieSectorXY(xc, yc, r, r, a, b, style, cw, o)
}

func (t *TCPDF) PieSectorXY(xc float64, yc float64, rx float64, ry float64, a float64, b float64, style string, cw float64, o float64, nc float64) {
		var line_style 
	var d float64
	style = "FD"
	cw = false
	o = 0
	nc = 2
	if t.state != 2 {
				return
	}

	if t.rtl {
				xc = t.w - xc
	}

	op := getPathPaintOperator(style)
	if op == "f" {
				line_style = []interface{}{
				}
	}

	if cw {
				d = b
				b = 360 - a + o
				a = 360 - d + o
	} else {
				b += o
				a += o
	}

	t._outellipticalarc(xc, yc, rx, ry, 0, a, b, true, nc)
	t._out(op)
}

func (t *TCPDF) ImageEps(file string, x float64, y float64, w float64, h float64, link interface{}, useBoundingBox bool, align string, palign string, border interface{}, fitonpage bool, fixoutvals bool) {
		var bx float64
	var r interface{}
	var b interface{}
	var color_name string
	var version interface{}
	var versexp interface{}
	var isU bool
	var color_cmd interface{}
	var cmd interface{}
	var len interface{}
	var line interface{}
	var ximg float64
	var version_str interface{}
	var regs *[]interface{}
	var by float64
	var j float64
	var chunks interface{}
	var dy float64
	var dx float64
	var max interface{}
	var skip bool
	var g interface{}
	var matches *[]interface{}
	var data interface{}
	x = null
	y = null
	w = 0
	h = 0
	link = ""
	useBoundingBox = true
	align = ""
	palign = ""
	border = 0
	fitonpage = false
	fixoutvals = false
	if t.state != 2 {
				return
	}

	if t.rasterize_vector_images && w > 0 && h > 0 {
				// convert EPS to raster image using GD or ImageMagick libraries
				return t.Image(file, x, y, w, h, "EPS", link, align, true, 300, palign, false, false, border, false, false, fitonpage)
	}

	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	k := t.k
	if file[0] == "@" {
				// image from string
				data = Substr(&ParamsSubstr{s: file, start: 1})
	} else {
				// EPS/AI file
				data = t.getCachedFileContents(file)
	}

	if data == FALSE {
				t.Error("EPS file not found: " + file)
	}

	regs := []interface{}{
	}
	// EPS/AI compatibility check (only checks files created by Adobe Illustrator!)

	PregMatch(&ParamsPregMatch{Pattern: `%%Creator:([^\r\n]+)`, Input: data, Matches: &regs})
	find
	Creator
	if len(regs) > 1 {
				version_str = strings.TrimSpace(regs[1])
				e + g + "Adobe Illustrator(R) 8.0"
				if strings.Index(version_str, "Adobe Illustrator") != false {
								versexp = strings.Split(" ", version_str)
								version = float64(versexp = versexp[:len(versexp)-1])
								if version >= 9 {
													t.Error("This version of Adobe Illustrator file is not supported: " + file)
								}
				}
	}

	// strip binary bytes in front of PS-header

	start := strings.Index(data, "%!PS-Adobe")
	if start > 0 {
				data = Substr(&ParamsSubstr{s: data, start: start})
	}

	// find BoundingBox params

	PregMatch(&ParamsPregMatch{Pattern: `%%BoundingBox:([^\r\n]+)`, Input: data, Matches: &regs})
	if len(regs) > 1 {
				list(x1, y1, x2, y2) = strings.Split(" ", strings.TrimSpace(regs[1]))
	} else {
				t.Error("No BoundingBox found in EPS/AI file: " + file)
	}

	start = strings.Index(data, "%%EndSetup")
	if start == false {
				start = strings.Index(data, "%%EndProlog")
	}

	if start == false {
				start = strings.Index(data, "%%BoundingBox")
	}

	data = Substr(&ParamsSubstr{s: data, start: start})
	end := strings.Index(data, "%%PageTrailer")
	if end == false {
				end = strings.Index(data, "showpage")
	}

	if end {
				data = Substr(&ParamsSubstr{s: data, start: 0, length: end})
	}

	// calculate image width and height on document

	if w <= 0 && h <= 0 {
				w = x2 - x1 / k
				h = y2 - y1 / k
	} else if w <= 0 {
				w = x2 - x1 / k * h / y2 - y1 / k
	} else if h <= 0 {
				h = y2 - y1 / k * w / x2 - x1 / k
	}

	// fit the image on available space

	list(w, h, x, y) = t.fitBlock(w, h, x, y, fitonpage)
	if t.rasterize_vector_images {
				// convert EPS to raster image using GD or ImageMagick libraries
				return t.Image(file, x, y, w, h, "EPS", link, align, true, 300, palign, false, false, border, false, false, fitonpage)
	}

	// set scaling factors

	scale_x := w / x2 - x1 / k
	scale_y := h / y2 - y1 / k
	// set alignment

	t.img_rb_y = y + h
	// set alignment

	if t.rtl {
				if palign == "L" {
								ximg = t.lMargin
				} else if palign == "C" {
								ximg = t.w + t.lMargin - t.rMargin - w / 2
				} else if palign == "R" {
								ximg = t.w - t.rMargin - w
				} else {
								ximg = x - w
				}
				t.img_rb_x = ximg
	} else {
				if palign == "L" {
								ximg = t.lMargin
				} else if palign == "C" {
								ximg = t.w + t.lMargin - t.rMargin - w / 2
				} else if palign == "R" {
								ximg = t.w - t.rMargin - w
				} else {
								ximg = x
				}
				t.img_rb_x = ximg + w
	}

	if useBoundingBox {
				dx = ximg * k - x1
				dy = y * k - y1
	} else {
				dx = ximg * k
				dy = y * k
	}

	// save the current graphic state

	t._out("q" + t.epsmarker)
	// translate

	t._out(fmt.Sprintf("%f %f %f %f %f %f cm", 1, 0, 0, 1, dx, dy + t.hPt - 2 * y * k - y2 - y1))
	// scale

	t._out(fmt.Sprintf("%f %f %f %f %f %f cm", scale_x, 0, 0, scale_y, x1 * 1 - scale_x, y2 * 1 - scale_y))
	// handle pc/unix/mac line endings

	lines := Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\r\n]+/si"), input: data.(string), limit: -1, flags: PREG_SPLIT_NO_EMPTY})
	u := 0
	cnt := len(lines)
	for i := 0;i < cnt;i++ {
		line = lines[i]
		if line == "" || line[0] == "%" {
						continue
		}

		len = len(line)
		// check for spot color names

		color_name = ""
		if strcasecmp("x", Substr(&ParamsSubstr{s: strings.TrimSpace(line), start: -1})) == 0 {
						if PregMatch(&ParamsPregMatch{Pattern: `\([^\)]*\)`, Input: line, Matches: &matches}) > 0 {
											// extract spot color name
											color_name = matches[0]
											// remove color name from string
											line = strings.ReplaceAll(line, " " + color_name, "")
											// remove pharentesis from color name
											color_name = Substr(&ParamsSubstr{s: color_name, start: 1, length: -1})
						}
		}

		chunks = strings.Split(" ", line)
		cmd = strings.TrimSpace(chunks = chunks[:len(chunks)-1])
		// RGB

		if cmd == "Xa" || cmd == "XA" {
						b = chunks = chunks[:len(chunks)-1]
						g = chunks = chunks[:len(chunks)-1]
						r = chunks = chunks[:len(chunks)-1]
						t._out("" + r + " " + g + " " + b + " " + ternary(cmd == "Xa","rg","RG"))
						// substr($line, 0, -2).'rg' -> in EPS (AI8): c m y k r g b rg!
						continue
		}

		skip = false
		if fixoutvals {
						// check for values outside the bounding box
						switch cmd {
						case "m":
						case "l":
						case "L":
							{
							// skip values outside bounding box
							for key, val := range chunks {
								if key % 2 == 0 && val < x1 || val > x2 {
															skip = true
								} else if key % 2 != 0 && val < y1 || val > y2 {
															skip = true
								}
							}
						}
		}

		switch cmd {
		case "m":
		case "l":
		case "v":
		case "y":
		case "c":
		case "k":
		case "K":
		case "g":
		case "G":
		case "s":
		case "S":
		case "J":
		case "j":
		case "w":
		case "M":
		case "d":
		case "n":
			{
			if skip {
								break
			}

			t._out(line)
			break
			}
		case "x":
			{
			// custom fill color

			if Empty(color_name) {
								// CMYK color
								list(col_c, col_m, col_y, col_k) = chunks
								t._out("" + col_c + " " + col_m + " " + col_y + " " + col_k + " k")
			} else {
								// Spot Color (CMYK + tint)
								list(col_c, col_m, col_y, col_k, col_t) = chunks
								t.AddSpotColor(color_name, col_c * 100, col_m * 100, col_y * 100, col_k * 100)
								color_cmd = fmt.Sprintf("/CS%d cs %f scn", t.spot_colors[color_name]["i"], 1 - col_t)
								t._out(color_cmd)
			}

			break
			}
		case "X":
			{
			// custom stroke color

			if Empty(color_name) {
								// CMYK color
								list(col_c, col_m, col_y, col_k) = chunks
								t._out("" + col_c + " " + col_m + " " + col_y + " " + col_k + " K")
			} else {
								// Spot Color (CMYK + tint)
								list(col_c, col_m, col_y, col_k, col_t) = chunks
								t.AddSpotColor(color_name, col_c * 100, col_m * 100, col_y * 100, col_k * 100)
								color_cmd = fmt.Sprintf("/CS%d CS %f SCN", t.spot_colors[color_name]["i"], 1 - col_t)
								t._out(color_cmd)
			}

			break
			}
		case "Y":
		case "N":
		case "V":
		case "L":
		case "C":
			{
			if skip {
								break
			}

			line[len - 1] = strings.ToLower(cmd)
			t._out(line)
			break
			}
		case "b":
		case "B":
			{
			t._out(cmd + "*")
			break
			}
		case "f":
		case "F":
			{
			if u > 0 {
								isU = false
								max = min(i + 5, cnt)
								for j = i + 1;j < max;j++ {
									isU = isU || lines[j] == "U" || lines[j] == "*U"
								}
								if isU {
														t._out("f*")
								}
			} else {
								t._out("f*")
			}

			break
			}
		case "*u":
			{
			u++
			break
			}
		case "*U":
			{
			u--
			break
			}
		}

	}
	// restore previous graphic state

	t._out(t.epsmarker + "Q")
	if !Empty(border) {
				bx = t.x
				by = t.y
				t.x = ximg
				if t.rtl {
								t.x += w
				}
				t.y = y
				t.Cell(w, h, "", border, 0, "", 0, "", 0, true)
				t.x = bx
				t.y = by
	}

	if link {
				t.Link(ximg, y, w, h, link, 0)
	}

	// set pointer to align the next text/objects

	switch align {
	case "T":
		{
		t.y = y
		t.x = t.img_rb_x
		break
		}
	case "M":
		{
		t.y = y + round(h / 2)
		t.x = t.img_rb_x
		break
		}
	case "B":
		{
		t.y = t.img_rb_y
		t.x = t.img_rb_x
		break
		}
	case "N":
		{
		t.SetY(t.img_rb_y)
		break
		}
	default:
	}

	t.endlinex = t.img_rb_x
}

func (t *TCPDF) SetBarcode(bc string) {
		bc = ""
	t.barcode = bc
}

func (t *TCPDF) GetBarcode() string {
		return t.barcode
}

func (t *TCPDF) Write1DBarcode(code string, _type interface{}, x float64, y float64, w float64, h float64, xres float64, style interface{}, align string) {
		var txtwidth float64
	var label string
	var xpos float64
	var wold float64
	var vpadding float64
	var padding float64
	var cellpadding map[string]float64
	var ypos float64
	var bw float64
	var hpadding float64
	x = null
	y = null
	w = null
	h = null
	xres = null
	style = []any{}
	align = ""
	if empty_string(strings.TrimSpace(code)) {
				return
	}

	require_once(dirname(__FILE__) + "/tcpdf_barcodes_1d.php")
	// save current graphic settings

	gvars := t.getGraphicVars()
	// create new barcode object

	barcodeobj := TCPDFBarcode(code, _type)
	arrcode := barcodeobj
	if Empty(arrcode) || arrcode["maxw"] <= 0 {
				t.Error("Error in 1D barcode string")
	}

	if arrcode["maxh"] <= 0 {
				arrcode["maxh"] = 1
	}

	// set default values

	if !style["position"] != nil {
				style["position"] = ""
	} else if style["position"] == "S" {
				// keep this for backward compatibility
				style["position"] = ""
				style["stretch"] = true
	}

	if !style["fitwidth"] != nil {
				if !style["stretch"] != nil {
								style["fitwidth"] = true
				} else {
								style["fitwidth"] = false
				}
	}

	if style["fitwidth"] {
				// disable stretch
				style["stretch"] = false
	}

	if !style["stretch"] != nil {
				if w == "" || w <= 0 {
								style["stretch"] = false
				} else {
								style["stretch"] = true
				}
	}

	if !style["fgcolor"] != nil {
				style["fgcolor"] = []float64{
					0,
					0,
					0,
				}
				// default black
	}

	if !style["bgcolor"] != nil {
				style["bgcolor"] = false
				// default transparent
	}

	if !style["border"] != nil {
				style["border"] = false
	}

	fontsize := 0
	if !style["text"] != nil {
				style["text"] = false
	}

	if style["text"] && style["font"] != nil {
				if style["fontsize"] != nil {
								fontsize = style["fontsize"]
				}
				t.SetFont(style["font"], "", fontsize)
	}

	if !style["stretchtext"] != nil {
				style["stretchtext"] = 4
	}

	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	if empty_string(w) || w <= 0 {
				if t.rtl {
								w = x - t.lMargin
				} else {
								w = t.w - t.rMargin - x
				}
	}

	// padding

	if !style["padding"] != nil {
				padding = 0
	} else if style["padding"] == "auto" {
				padding = 10 * w / arrcode["maxw"] + 20
	} else {
				padding = FloatVal(style["padding"])
	}

	// horizontal padding

	if !style["hpadding"] != nil {
				hpadding = padding
	} else if style["hpadding"] == "auto" {
				hpadding = 10 * w / arrcode["maxw"] + 20
	} else {
				hpadding = FloatVal(style["hpadding"])
	}

	// vertical padding

	if !style["vpadding"] != nil {
				vpadding = padding
	} else if style["vpadding"] == "auto" {
				vpadding = hpadding / 2
	} else {
				vpadding = FloatVal(style["vpadding"])
	}

	// calculate xres (single bar width)

	max_xres := w - 2 * hpadding / arrcode["maxw"]
	if style["stretch"] {
				xres = max_xres
	} else {
				if empty_string(xres) {
								xres = 0.141 * t.k
								// default bar width = 0.4 mm
				}
				if xres > max_xres {
								// correct xres to fit on $w
								xres = max_xres
				}
				if style["padding"] != nil && style["padding"] == "auto" || style["hpadding"] != nil && style["hpadding"] == "auto" {
								hpadding = 10 * xres
								if style["vpadding"] != nil && style["vpadding"] == "auto" {
													vpadding = hpadding / 2
								}
				}
	}

	if style["fitwidth"] {
				wold = w
				w = arrcode["maxw"] * xres + 2 * hpadding
				if style["cellfitalign"] != nil {
								switch style["cellfitalign"] {
								case "L":
									{
									if t.rtl {
															x -= wold - w
									}
									break
									}
								case "R":
									{
									if !t.rtl {
															x += wold - w
									}
									break
									}
								case "C":
									{
									if t.rtl {
															x -= wold - w / 2
									} else {
															x += wold - w / 2
									}
									break
									}
								default:
								}
				}
	}

	text_height := t.GetCellHeight(fontsize / t.k)
	// height

	if empty_string(h) || h <= 0 {
				// set default height
				h = arrcode["maxw"] * xres / 3 + 2 * vpadding + text_height
	}

	barh := h - text_height - 2 * vpadding
	if barh <= 0 {
				// try to reduce font or padding to fit barcode on available height
				if text_height > h {
								fontsize = h * t.k / 4 * t.cell_height_ratio
								text_height = t.GetCellHeight(fontsize / t.k)
								t.SetFont(style["font"], "", fontsize)
				}
				if vpadding > 0 {
								vpadding = h - text_height / 4
				}
				barh = h - text_height - 2 * vpadding
	}

	// fit the barcode on available space

	list(w, h, x, y) = t.fitBlock(w, h, x, y, false)
	// set alignment

	t.img_rb_y = y + h
	// set alignment

	if t.rtl {
				if style["position"] == "L" {
								xpos = t.lMargin
				} else if style["position"] == "C" {
								xpos = t.w + t.lMargin - t.rMargin - w / 2
				} else if style["position"] == "R" {
								xpos = t.w - t.rMargin - w
				} else {
								xpos = x - w
				}
				t.img_rb_x = xpos
	} else {
				if style["position"] == "L" {
								xpos = t.lMargin
				} else if style["position"] == "C" {
								xpos = t.w + t.lMargin - t.rMargin - w / 2
				} else if style["position"] == "R" {
								xpos = t.w - t.rMargin - w
				} else {
								xpos = x
				}
				t.img_rb_x = xpos + w
	}

	xpos_rect := xpos
	if !style["align"] != nil {
				style["align"] = "C"
	}

	switch style["align"] {
	case "L":
		{
		xpos = xpos_rect + hpadding
		break
		}
	case "R":
		{
		xpos = xpos_rect + w - arrcode["maxw"] * xres - hpadding
		break
		}
	case "C":
	default:
	}

	xpos_text := xpos
	// barcode is always printed in LTR direction

	tempRTL := t.rtl
	t.rtl = false
	// print background color

	if style["bgcolor"] {
				t.Rect(xpos_rect, y, w, h, ternary(style["border"],"DF","F"), "", style["bgcolor"])
	} else if style["border"] {
				t.Rect(xpos_rect, y, w, h, "D")
	}

	// set foreground color

	t.SetDrawColorArray(style["fgcolor"])
	t.SetTextColorArray(style["fgcolor"])
	// print bars

	for k, v := range arrcode["bcode"] {
		bw = v["w"] * xres
		if v["t"] {
						// draw a vertical bar
						ypos = y + vpadding + v["p"] * barh / arrcode["maxh"]
						t.Rect(xpos, ypos, bw, v["h"] * barh / arrcode["maxh"], "F", []interface{}{
						}, style["fgcolor"])
		}

		xpos += bw
	}

	// print text

	if style["text"] {
				if style["label"] != nil && !empty_string(style["label"]) {
								label = style["label"]
				} else {
								label = code
				}
				txtwidth = arrcode["maxw"] * xres
				if t.GetStringWidth(label) > txtwidth {
								style["stretchtext"] = 2
				}
				// print text
				t.x = xpos_text
				t.y = y + vpadding + barh
				cellpadding = t.cell_padding
				t.SetCellPadding(0)
				t.Cell(txtwidth, 0, label, 0, 0, "C", false, "", style["stretchtext"], false, "T", "T")
				t.cell_padding = cellpadding
	}

	// restore original direction

	t.rtl = tempRTL
	// restore previous settings

	t.setGraphicVars(gvars)
	// set pointer to align the next text/objects

	switch align {
	case "T":
		{
		t.y = y
		t.x = t.img_rb_x
		break
		}
	case "M":
		{
		t.y = y + round(h / 2)
		t.x = t.img_rb_x
		break
		}
	case "B":
		{
		t.y = t.img_rb_y
		t.x = t.img_rb_x
		break
		}
	case "N":
		{
		t.SetY(t.img_rb_y)
		break
		}
	default:
	}

	t.endlinex = t.img_rb_x
}

func (t *TCPDF) Write2DBarcode(code string, _type interface{}, x float64, y float64, w float64, h float64, style float64, align string, distort bool) {
		var c float64
	var xr float64
	var xpos float64
	var maxw float64
	x = null
	y = null
	w = null
	h = null
	style = []any{}
	align = ""
	distort = false
	if empty_string(strings.TrimSpace(code)) {
				return
	}

	require_once(dirname(__FILE__) + "/tcpdf_barcodes_2d.php")
	// save current graphic settings

	gvars := t.getGraphicVars()
	// create new barcode object

	barcodeobj := TCPDF2DBarcode(code, _type)
	arrcode := barcodeobj
	if Empty(arrcode) || !arrcode["num_rows"] != nil || arrcode["num_rows"] == 0 || !arrcode["num_cols"] != nil || arrcode["num_cols"] == 0 {
				t.Error("Error in 2D barcode string")
	}

	// set default values

	if !style["position"] != nil {
				style["position"] = ""
	}

	if !style["fgcolor"] != nil {
				style["fgcolor"] = []float64{
					0,
					0,
					0,
				}
				// default black
	}

	if !style["bgcolor"] != nil {
				style["bgcolor"] = false
				// default transparent
	}

	if !style["border"] != nil {
				style["border"] = false
	}

	// padding

	if !style["padding"] != nil {
				style["padding"] = 0
	} else if style["padding"] == "auto" {
				style["padding"] = 4
	}

	if !style["hpadding"] != nil {
				style["hpadding"] = style["padding"]
	} else if style["hpadding"] == "auto" {
				style["hpadding"] = 4
	}

	if !style["vpadding"] != nil {
				style["vpadding"] = style["padding"]
	} else if style["vpadding"] == "auto" {
				style["vpadding"] = 4
	}

	hpad := 2 * style["hpadding"]
	vpad := 2 * style["vpadding"]
	// cell (module) dimension

	if !style["module_width"] != nil {
				style["module_width"] = 1
				// width of a single module in points
	}

	if !style["module_height"] != nil {
				style["module_height"] = 1
				// height of a single module in points
	}

	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	// number of barcode columns and rows

	rows := arrcode["num_rows"]
	cols := arrcode["num_cols"]
	if rows <= 0 || cols <= 0 {
				t.Error("Error in 2D barcode string")
	}

	// module width and height

	mw := style["module_width"]
	mh := style["module_height"]
	if mw <= 0 || mh <= 0 {
				t.Error("Error in 2D barcode string")
	}

	// get max dimensions

	if t.rtl {
				maxw = x - t.lMargin
	} else {
				maxw = t.w - t.rMargin - x
	}

	maxh := t.h - t.tMargin - t.bMargin
	ratioHW := rows * mh + hpad / cols * mw + vpad
	ratioWH := cols * mw + vpad / rows * mh + hpad
	if !distort {
				if maxw * ratioHW > maxh {
								maxw = maxh * ratioWH
				}
				if maxh * ratioWH > maxw {
								maxh = maxw * ratioHW
				}
	}

	// set maximum dimensions

	if w > maxw {
				w = maxw
	}

	if h > maxh {
				h = maxh
	}

	// set dimensions

	if empty_string(w) || w <= 0 && empty_string(h) || h <= 0 {
				w = cols + hpad * mw / t.k
				h = rows + vpad * mh / t.k
	} else if w == "" || w <= 0 {
				w = h * ratioWH
	} else if h == "" || h <= 0 {
				h = w * ratioHW
	}

	// barcode size (excluding padding)

	bw := w * cols / cols + hpad
	bh := h * rows / rows + vpad
	// dimension of single barcode cell unit

	cw := bw / cols
	ch := bh / rows
	if !distort {
				if cw / ch > mw / mh {
								// correct horizontal distortion
								cw = ch * mw / mh
								bw = cw * cols
								style["hpadding"] = w - bw / 2 * cw
				} else {
								// correct vertical distortion
								ch = cw * mh / mw
								bh = ch * rows
								style["vpadding"] = h - bh / 2 * ch
				}
	}

	// fit the barcode on available space

	list(w, h, x, y) = t.fitBlock(w, h, x, y, false)
	// set alignment

	t.img_rb_y = y + h
	// set alignment

	if t.rtl {
				if style["position"] == "L" {
								xpos = t.lMargin
				} else if style["position"] == "C" {
								xpos = t.w + t.lMargin - t.rMargin - w / 2
				} else if style["position"] == "R" {
								xpos = t.w - t.rMargin - w
				} else {
								xpos = x - w
				}
				t.img_rb_x = xpos
	} else {
				if style["position"] == "L" {
								xpos = t.lMargin
				} else if style["position"] == "C" {
								xpos = t.w + t.lMargin - t.rMargin - w / 2
				} else if style["position"] == "R" {
								xpos = t.w - t.rMargin - w
				} else {
								xpos = x
				}
				t.img_rb_x = xpos + w
	}

	xstart := xpos + style["hpadding"] * cw
	ystart := y + style["vpadding"] * ch
	// barcode is always printed in LTR direction

	tempRTL := t.rtl
	t.rtl = false
	// print background color

	if style["bgcolor"] {
				t.Rect(xpos, y, w, h, ternary(style["border"],"DF","F"), "", style["bgcolor"])
	} else if style["border"] {
				t.Rect(xpos, y, w, h, "D")
	}

	// set foreground color

	t.SetDrawColorArray(style["fgcolor"])
	// print barcode cells

	// for each row

	for r := 0;r < rows;r++ {
		xr = xstart
		// for each column

		for c = 0;c < cols;c++ {
			if arrcode["bcode"][r][c] == 1 {
								// draw a single barcode cell
								t.Rect(xr, ystart, cw, ch, "F", []interface{}{
								}, style["fgcolor"])
			}

			xr += cw
		}
		ystart += ch
	}
	// restore original direction

	t.rtl = tempRTL
	// restore previous settings

	t.setGraphicVars(gvars)
	// set pointer to align the next text/objects

	switch align {
	case "T":
		{
		t.y = y
		t.x = t.img_rb_x
		break
		}
	case "M":
		{
		t.y = y + round(h / 2)
		t.x = t.img_rb_x
		break
		}
	case "B":
		{
		t.y = t.img_rb_y
		t.x = t.img_rb_x
		break
		}
	case "N":
		{
		t.SetY(t.img_rb_y)
		break
		}
	default:
	}

	t.endlinex = t.img_rb_x
}

func (t *TCPDF) GetMargins() interface{} {
		ret := map[string]interface{}{
		"left": t.lMargin,
		"right": t.rMargin,
		"top": t.tMargin,
		"bottom": t.bMargin,
		"header": t.header_margin,
		"footer": t.footer_margin,
		"cell": t.cell_padding,
		"padding_left": t.cell_padding["L"],
		"padding_top": t.cell_padding["T"],
		"padding_right": t.cell_padding["R"],
		"padding_bottom": t.cell_padding["B"],
	}
	return ret
}

func (t *TCPDF) GetOriginalMargins() interface{} {
		ret := map[string]float64{
		"left": t.original_lMargin,
		"right": t.original_rMargin,
	}
	return ret
}

func (t *TCPDF) GetFontSize() float64 {
		return t.fontSize
}

func (t *TCPDF) GetFontSizePt() float64 {
		return t.fontSizePt
}

func (t *TCPDF) GetFontFamily() string {
		return t.fontFamily
}

func (t *TCPDF) GetFontStyle() string {
		return t.fontStyle
}

func (t *TCPDF) FixHTMLCode(html string, default_css string, tagvs interface{}, tidy_options interface{}) string {
		default_css = ""
	tagvs = null
	tidy_options = null
	return fixHTMLCode(html, default_css, tagvs, tidy_options, t.tagvspaces)
}

func (t *TCPDF) getCSSBorderWidth(width string) float64 {
		if width == "thin" {
				width = 2 / t.k
	} else if width == "medium" {
				width = 4 / t.k
	} else if width == "thick" {
				width = 6 / t.k
	} else {
				width = t.GetHTMLUnitToUnits(width, 1, "px", false)
	}

	return width
}

func (t *TCPDF) getCSSBorderDashStyle(style string) float64 {
		switch strings.ToLower(style) {
	case "none":
	case "hidden":
		{
		dash := -1
		break
		}
	case "dotted":
		{
		dash = 1
		break
		}
	case "dashed":
		{
		dash = 3
		break
		}
	case "double":
	case "groove":
	case "ridge":
	case "inset":
	case "outset":
	case "solid":
	default:
	}

	return dash
}

func (t *TCPDF) getCSSBorderStyle(cssborder string) interface{} {
		bprop := Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\s]+/"), input: strings.TrimSpace(cssborder).(string)})
	count := len(bprop)
	if count > 0 && bprop[count - 1] == "!important" {
				delete(bprop, count - 1)
				count--
	}

	border := []interface{}{
	}
	// value to be returned

	switch count {
	case 2:
		{
		width := "medium"
		style := bprop[0]
		color := bprop[1]
		break
		}
	case 1:
		{
		width = "medium"
		style = bprop[0]
		color = "black"
		break
		}
	case 0:
		{
		width = "medium"
		style = "solid"
		color = "black"
		break
		}
	default:
	}

	if style == "none" {
				return []interface{}{
				}
	}

	border["cap"] = "square"
	border["join"] = "miter"
	border["dash"] = t.getCSSBorderDashStyle(style)
	if border["dash"] < 0 {
				return []interface{}{
				}
	}

	border["width"] = t.getCSSBorderWidth(width)
	border["color"] = convertHTMLColorToDec(color, t.spot_colors)
	return border
}

func (t *TCPDF) GetCSSPadding(csspadding string, width float64) interface{} {
		width = 0
	padding := Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\s]+/"), input: strings.TrimSpace(csspadding).(string)})
	cell_padding := []interface{}{
	}
	// value to be returned

	switch len(padding) {
	case 4:
		{
		cell_padding["T"] = padding[0]
		cell_padding["R"] = padding[1]
		cell_padding["B"] = padding[2]
		cell_padding["L"] = padding[3]
		break
		}
	case 3:
		{
		cell_padding["T"] = padding[0]
		cell_padding["R"] = padding[1]
		cell_padding["B"] = padding[2]
		cell_padding["L"] = padding[1]
		break
		}
	case 2:
		{
		cell_padding["T"] = padding[0]
		cell_padding["R"] = padding[1]
		cell_padding["B"] = padding[0]
		cell_padding["L"] = padding[1]
		break
		}
	case 1:
		{
		cell_padding["T"] = padding[0]
		cell_padding["R"] = padding[0]
		cell_padding["B"] = padding[0]
		cell_padding["L"] = padding[0]
		break
		}
	default:
	}

	if width == 0 {
				width = t.w - t.lMargin - t.rMargin
	}

	cell_padding["T"] = t.GetHTMLUnitToUnits(cell_padding["T"], width, "px", false)
	cell_padding["R"] = t.GetHTMLUnitToUnits(cell_padding["R"], width, "px", false)
	cell_padding["B"] = t.GetHTMLUnitToUnits(cell_padding["B"], width, "px", false)
	cell_padding["L"] = t.GetHTMLUnitToUnits(cell_padding["L"], width, "px", false)
	return cell_padding
}

func (t *TCPDF) GetCSSMargin(cssmargin string, width float64) interface{} {
		width = 0
	margin := Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\s]+/"), input: strings.TrimSpace(cssmargin).(string)})
	cell_margin := []interface{}{
	}
	// value to be returned

	switch len(margin) {
	case 4:
		{
		cell_margin["T"] = margin[0]
		cell_margin["R"] = margin[1]
		cell_margin["B"] = margin[2]
		cell_margin["L"] = margin[3]
		break
		}
	case 3:
		{
		cell_margin["T"] = margin[0]
		cell_margin["R"] = margin[1]
		cell_margin["B"] = margin[2]
		cell_margin["L"] = margin[1]
		break
		}
	case 2:
		{
		cell_margin["T"] = margin[0]
		cell_margin["R"] = margin[1]
		cell_margin["B"] = margin[0]
		cell_margin["L"] = margin[1]
		break
		}
	case 1:
		{
		cell_margin["T"] = margin[0]
		cell_margin["R"] = margin[0]
		cell_margin["B"] = margin[0]
		cell_margin["L"] = margin[0]
		break
		}
	default:
	}

	if width == 0 {
				width = t.w - t.lMargin - t.rMargin
	}

	cell_margin["T"] = t.GetHTMLUnitToUnits(strings.ReplaceAll(cell_margin["T"], "auto", "0"), width, "px", false)
	cell_margin["R"] = t.GetHTMLUnitToUnits(strings.ReplaceAll(cell_margin["R"], "auto", "0"), width, "px", false)
	cell_margin["B"] = t.GetHTMLUnitToUnits(strings.ReplaceAll(cell_margin["B"], "auto", "0"), width, "px", false)
	cell_margin["L"] = t.GetHTMLUnitToUnits(strings.ReplaceAll(cell_margin["L"], "auto", "0"), width, "px", false)
	return cell_margin
}

func (t *TCPDF) GetCSSBorderMargin(cssbspace string, width float64) interface{} {
		width = 0
	space := Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\s]+/"), input: strings.TrimSpace(cssbspace).(string)})
	border_spacing := []interface{}{
	}
	// value to be returned

	switch len(space) {
	case 2:
		{
		border_spacing["H"] = space[0]
		border_spacing["V"] = space[1]
		break
		}
	case 1:
		{
		border_spacing["H"] = space[0]
		border_spacing["V"] = space[0]
		break
		}
	default:
	}

	if width == 0 {
				width = t.w - t.lMargin - t.rMargin
	}

	border_spacing["H"] = t.GetHTMLUnitToUnits(border_spacing["H"], width, "px", false)
	border_spacing["V"] = t.GetHTMLUnitToUnits(border_spacing["V"], width, "px", false)
	return border_spacing
}

func (t *TCPDF) getCSSFontSpacing(spacing string, parent float64) float64 {
		parent = 0
	val := 0
	// value to be returned

	spacing = strings.TrimSpace(spacing)
	switch spacing {
	case "normal":
		{
		val = 0
		break
		}
	case "inherit":
		{
		if parent == "normal" {
						val = 0
		} else {
						val = parent
		}

		break
		}
	default:
	}

	return val
}

func (t *TCPDF) getCSSFontStretching(stretch string, parent float64) float64 {
		parent = 100
	val := 100
	// value to be returned

	stretch = strings.TrimSpace(stretch)
	switch stretch {
	case "ultra-condensed":
		{
		val = 40
		break
		}
	case "extra-condensed":
		{
		val = 55
		break
		}
	case "condensed":
		{
		val = 70
		break
		}
	case "semi-condensed":
		{
		val = 85
		break
		}
	case "normal":
		{
		val = 100
		break
		}
	case "semi-expanded":
		{
		val = 115
		break
		}
	case "expanded":
		{
		val = 130
		break
		}
	case "extra-expanded":
		{
		val = 145
		break
		}
	case "ultra-expanded":
		{
		val = 160
		break
		}
	case "wider":
		{
		val = parent + 10
		break
		}
	case "narrower":
		{
		val = parent - 10
		break
		}
	case "inherit":
		{
		if parent == "normal" {
						val = 100
		} else {
						val = parent
		}

		break
		}
	default:
	}

	return val
}

func (t *TCPDF) GetHTMLFontUnits(val string, refsize float64, parent_size float64, defaultunit string) float64 {
		refsize = 12
	parent_size = 12
	defaultunit = "pt"
	refsize = getFontRefSize(refsize)
	parent_size = getFontRefSize(parent_size, refsize)
	switch val {
	case "xx-small":
		{
		size := refsize - 4
		break
		}
	case "x-small":
		{
		size = refsize - 3
		break
		}
	case "small":
		{
		size = refsize - 2
		break
		}
	case "medium":
		{
		size = refsize
		break
		}
	case "large":
		{
		size = refsize + 2
		break
		}
	case "x-large":
		{
		size = refsize + 4
		break
		}
	case "xx-large":
		{
		size = refsize + 6
		break
		}
	case "smaller":
		{
		size = parent_size - 3
		break
		}
	case "larger":
		{
		size = parent_size + 3
		break
		}
	default:
	}

	return size
}

func (t *TCPDF) getHtmlDomArray(html string) interface{} {
		var ttm map[string]interface{}
	var i float64
	var tagname interface{}
	var tag *[]interface{}
	var element interface{}
	var html_b interface{}
	var parent float64
	var borderstyle interface{}
	var parentkey float64
	var brd_colors interface{}
	var dec interface{}
	var cssdata 
	var colspan float64
	var headsize float64
	var cellside map[string]string
	var brd_widths interface{}
	var fsize interface{}
	var html_a interface{}
	var _type 
	var brd_styles string
	var decors interface{}
	var lineheight float64
	// set inheritable properties fot the first void element

	// possible inheritable properties are: azimuth, border-collapse, border-spacing, caption-side, color, cursor, direction, empty-cells, font, font-family, font-stretch, font-size, font-size-adjust, font-style, font-variant, font-weight, letter-spacing, line-height, list-style, list-style-image, list-style-position, list-style-type, orphans, page, page-break-inside, quotes, speak, speak-header, text-align, text-indent, text-transform, volume, white-space, widows, word-spacing

	dom := []map[string]interface{}{
		map[string]interface{}{
			"tag": false,
			"block": false,
			"value": "",
			"parent": 0,
			"hide": false,
			"fontname": t.fontFamily,
			"fontstyle": t.fontStyle,
			"fontsize": t.fontSizePt,
			"font-stretch": t.font_stretching,
			"letter-spacing": t.font_spacing,
			"stroke": t.textstrokewidth,
			"fill": t.textrendermode % 2 == 0,
			"clip": t.textrendermode > 3,
			"line-height": t.cell_height_ratio,
			"bgcolor": false,
			"fgcolor": t.fgcolor,
			"strokecolor": t.strokecolor,
			"align": "",
			"listtype": "",
			"text-indent": 0,
			"text-transform": "",
			"border": []interface{}{
			},
			"dir": ternary(t.rtl,"rtl","ltr"),
			"width": 0,
			"height": 0,
			"x": 0,
			"y": 0,
			"w": 0,
			"h": 0,
			"l": 0,
			"t": 0,
			"r": 0,
			"b": 0,
			"padding": map[string]float64{
				"T": 0,
				"R": 0,
				"B": 0,
				"L": 0,
			},
			"margin": map[string]float64{
				"T": 0,
				"R": 0,
				"B": 0,
				"L": 0,
			},
			"border-spacing": map[string]float64{
				"H": 0,
				"V": 0,
			},
			"border-collapse": "separate",
		},
	}
	if html == "" || html == nil {
				return dom
	}

	// array of CSS styles ( selector => properties).

	css := []interface{}{
	}
	// get CSS array defined at previous call

	matches := []interface{}{
	}
	if preg_match_all("/<cssarray>([^\<]*?)<\/cssarray>/is", html, matches) > 0 {
				if matches[1][0] != nil {
								css = append(css, json_decode(t.Unhtmlentities(matches[1][0]), true)...)
				}
				html = preg_replace("/<cssarray>(.*?)<\/cssarray>/is", "", html)
	}

	// extract external CSS files

	matches = []interface{}{
	}
	if preg_match_all("/<link([^\>]*?)>/is", html, matches) > 0 {
				for key, link := range matches[1] {
					_type = []interface{}{
					}
					if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?s)type[\s]*=[\s]*"text\`, Input: link, Matches: &_type})== 1 {
										_type = []interface{}{
										}
										PregMatch(&ParamsPregMatch{Pattern: `media[\s]*=[\s]*"([^"]*)"`, Input: link, Matches: &_type})
										// get 'all' and 'print' media, other media types are discarded
										// (all, braille, embossed, handheld, print, projection, screen, speech, tty, tv)
										if Empty(_type) || _type[1] != nil && _type[1] == "all" || _type[1] == "print" {
																_type = []interface{}{
																}
																if PregMatch(&ParamsPregMatch{Pattern: `href[\s]*=[\s]*"([^"]*)"`, Input: link, Matches: &_type}) > 0 {
																							// read CSS data file
																							cssdata = t.getCachedFileContents(strings.TrimSpace(_type[1]))
																							if cssdata != FALSE && len(cssdata) > 0 {
																															css = append(css, extractCSSproperties(cssdata)...)
																							}
																}
										}
					}
				}
	}

	// extract style tags

	matches = []interface{}{
	}
	if preg_match_all("/<style([^\>]*?)>([^\<]*?)<\/style>/is", html, matches) > 0 {
				for key, media := range matches[1] {
					_type = []interface{}{
					}
					PregMatch(&ParamsPregMatch{Pattern: `media[\s]*=[\s]*"([^"]*)"`, Input: media, Matches: &_type})
					// get 'all' and 'print' media, other media types are discarded
					// (all, braille, embossed, handheld, print, projection, screen, speech, tty, tv)
					if Empty(_type) || _type[1] != nil && _type[1] == "all" || _type[1] == "print" {
										cssdata = matches[2][key]
										css = append(css, extractCSSproperties(cssdata)...)
					}
				}
	}

	// create a special tag to contain the CSS array (used for table content)

	csstagarray := "<cssarray>" + htmlentities(json_encode(css)) + "</cssarray>"
	// remove head and style blocks

	html = preg_replace("/<head([^\>]*?)>(.*?)<\/head>/is", "", html)
	html = preg_replace("/<style([^\>]*?)>([^\<]*?)<\/style>/is", "", html)
	// define block tags

	blocktags := []string{
		"blockquote",
		"br",
		"dd",
		"dl",
		"div",
		"dt",
		"h1",
		"h2",
		"h3",
		"h4",
		"h5",
		"h6",
		"hr",
		"li",
		"ol",
		"p",
		"pre",
		"ul",
		"tcpdf",
		"table",
		"tr",
		"td",
	}
	// define self-closing tags

	selfclosingtags := []string{
		"area",
		"base",
		"basefont",
		"br",
		"hr",
		"input",
		"img",
		"link",
		"meta",
	}
	// remove all unsupported tags (the line below lists all supported tags)

	html = strip_tags(html, "<marker/><a><b><blockquote><body><br><br/><dd><del><div><dl><dt><em><font><form><h1><h2><h3><h4><h5><h6><hr><hr/><i><img><input><label><li><ol><option><p><pre><s><select><small><span><strike><strong><sub><sup><table><tablehead><tcpdf><td><textarea><th><thead><tr><tt><u><ul>")
	// replace some blank characters

	html = preg_replace("/<pre/", "<xre", html)
	// preserve pre tag

	html = preg_replace("/<(table|tr|td|th|tcpdf|blockquote|dd|div|dl|dt|form|h1|h2|h3|h4|h5|h6|br|hr|li|ol|ul|p)([^\>]*)>[\n\r\t]+/", "<\\1\\2>", html)
	html = preg_replace("@(\r\n|\r)@", "\n", html)
	repTable := map[string]string{
		"\t": " ",
		"\0": " ",
		"\x0B": " ",
		"\\": "\\\\",
	}
	html = strtr(html, repTable)
	offset := 0
	for offset < len(html) && pos := strings.Index(html, "</pre>") != false {
		html_a = Substr(&ParamsSubstr{s: html, start: 0, length: offset})
		html_b = Substr(&ParamsSubstr{s: html, start: offset, length: pos - offset + 6})
		for PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)<xre([^\>]*)>(.*?)\n(.*?)</pre>`, Input: html_b}) {
			// preserve newlines on <pre> tag

			html_b = preg_replace("'<xre([^\>]*)>(.*?)\n(.*?)</pre>'si", "<xre\\1>\\2<br />\\3</pre>", html_b)
		}

		for PregMatch(&ParamsPregMatch{Pattern: "'<xre([^\>]*)>(.*?)" + t.re_space["p"] + "(.*?)</pre>'" + t.re_space["m"], Input: html_b}) {
			// preserve spaces on <pre> tag

			html_b = preg_replace("'<xre([^\>]*)>(.*?)" + t.re_space["p"] + "(.*?)</pre>'" + t.re_space["m"], "<xre\\1>\\2&nbsp;\\3</pre>", html_b)
		}

		html = html_a + html_b + Substr(&ParamsSubstr{s: html, start: pos + 6})
		offset = len(html_a + html_b)
	}

	offset = 0
	for offset < len(html) && pos = strings.Index(html, "</textarea>") != false {
		html_a = Substr(&ParamsSubstr{s: html, start: 0, length: offset})
		html_b = Substr(&ParamsSubstr{s: html, start: offset, length: pos - offset + 11})
		for PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)<textarea([^\>]*)>(.*?)\n(.*?)</textarea>`, Input: html_b}) {
			// preserve newlines on <textarea> tag

			html_b = preg_replace("'<textarea([^\>]*)>(.*?)\n(.*?)</textarea>'si", "<textarea\\1>\\2<TBR>\\3</textarea>", html_b)
			html_b = preg_replace("'<textarea([^\>]*)>(.*?)[\"](.*?)</textarea>'si", "<textarea\\1>\\2''\\3</textarea>", html_b)
		}

		html = html_a + html_b + Substr(&ParamsSubstr{s: html, start: pos + 11})
		offset = len(html_a + html_b)
	}

	html = preg_replace("/([\s]*)<option/si", "<option", html)
	html = preg_replace("/<\/option>([\s]*)/si", "</option>", html)
	offset = 0
	for offset < len(html) && pos = strings.Index(html, "</option>") != false {
		html_a = Substr(&ParamsSubstr{s: html, start: 0, length: offset})
		html_b = Substr(&ParamsSubstr{s: html, start: offset, length: pos - offset + 9})
		for PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)<option([^\>]*)>(.*?)</option>`, Input: html_b}) {
			html_b = preg_replace("'<option([\s]+)value=\"([^\"]*)\"([^\>]*)>(.*?)</option>'si", "\\2#!TaB!#\\4#!NwL!#", html_b)
			html_b = preg_replace("'<option([^\>]*)>(.*?)</option>'si", "\\2#!NwL!#", html_b)
		}

		html = html_a + html_b + Substr(&ParamsSubstr{s: html, start: pos + 9})
		offset = len(html_a + html_b)
	}

	if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)</select`, Input: html})== 1 {
				html = preg_replace("'<select([^\>]*)>'si", "<select\\1 opt=\"", html)
				html = preg_replace("'#!NwL!#</select>'si", "\" />", html)
	}

	html = strings.ReplaceAll(html, "\n", " ")
	// restore textarea newlines

	html = strings.ReplaceAll(html, "<TBR>", "\n")
	// remove extra spaces from code

	html = preg_replace("/[\s]+<\/(table|tr|ul|ol|dl)>/", "</\\1>", html)
	html = preg_replace("/" + t.re_space["p"] + "+<\/(td|th|li|dt|dd)>/" + t.re_space["m"], "</\\1>", html)
	html = preg_replace("/[\s]+<(tr|td|th|li|dt|dd)/", "<\\1", html)
	html = preg_replace("/" + t.re_space["p"] + "+<(ul|ol|dl|br)/" + t.re_space["m"], "<\\1", html)
	html = preg_replace("/<\/(table|tr|td|th|blockquote|dd|dt|dl|div|dt|h1|h2|h3|h4|h5|h6|hr|li|ol|ul|p)>[\s]+</", "</\\1><", html)
	html = preg_replace("/<\/(td|th)>/", "<marker style="font-size:0"/></\\1>", html)
	html = preg_replace("/<\/table>([\s]*)<marker style="font-size:0"\/>/", "</table>", html)
	html = preg_replace("/" + t.re_space["p"] + "+<img/" + t.re_space["m"], Chr(32) + "<img", html)
	html = preg_replace("/<img([^\>]*)>[\s]+([^\<])/xi", "<img\\1>&nbsp;\\2", html)
	html = preg_replace("/<img([^\>]*)>/xi", "<img\\1><span><marker style="font-size:0"/></span>", html)
	html = preg_replace("/<xre/", "<pre", html)
	// restore pre tag

	html = preg_replace("/<textarea([^\>]*)>([^\<]*)<\/textarea>/xi", "<textarea\\1 value="\\2" />", html)
	html = preg_replace("/<li([^\>]*)><\/li>/", "<li\\1>&nbsp;</li>", html)
	html = preg_replace("/<li([^\>]*)>" + t.re_space["p"] + "*<img/" + t.re_space["m"], "<li\\1><font size="1">&nbsp;</font><img", html)
	html = preg_replace("/<([^\>\/]*)>[\s]/", "<\\1>&nbsp;", html)
	// preserve some spaces

	html = preg_replace("/[\s]<\/([^\>]*)>/", "&nbsp;</\\1>", html)
	// preserve some spaces

	html = preg_replace("/<su([bp])/", "<zws/><su\\1", html)
	// fix sub/sup alignment

	html = preg_replace("/<\/su([bp])>/", "</su\\1><zws/>", html)
	// fix sub/sup alignment

	html = preg_replace("/" + t.re_space["p"] + "+/" + t.re_space["m"], Chr(32), html)
	// replace multiple spaces with a single space

	// trim string

	html = t.StringTrim(html)
	// fix br tag after li

	html = preg_replace("/<li><br([^\>]*)>/", "<li> <br\\1>", html)
	// fix first image tag alignment

	html = preg_replace("/^<img/", "<span style="font-size:0"><br /></span> <img", html, 1)
	// pattern for generic tag

	tagpattern := "/(<[^>]+>)/"
	// explodes the string

	a := Preg_split(&ParamsPregSplit{pattern: phpRegexToGo(tagpattern), input: html.(string), limit: -1, flags: PREG_SPLIT_DELIM_CAPTURE | PREG_SPLIT_NO_EMPTY})
	// count elements

	maxel := len(a)
	elkey := 0
	thead := false
	// true when we are inside the THEAD tag

	key := 1
	level := []interface{}{
	}
	level = append(level, 0)
	// root

	for elkey < maxel {
		dom[key] = []interface{}{
		}
		element = a[elkey]
		dom[key]["elkey"] = elkey
		if PregMatch(&ParamsPregMatch{Pattern: tagpattern, Input: element})== 1 {
						// html tag
						element = Substr(&ParamsSubstr{s: element, start: 1, length: -1})
						// get tag name
						PregMatch(&ParamsPregMatch{Pattern: `[\`, Input: element, Matches: &tag})
						tagname = strings.ToLower(tag[1])
						// check if we are inside a table header
						if tagname == "thead" {
											if element[0] == "/" {
																	thead = false
											} else {
																	thead = true
											}
											elkey++
											continue
						}
						dom[key]["tag"] = true
						dom[key]["value"] = tagname
						if slices.Contains(blocktags, dom[key]["value"]) {
											dom[key]["block"] = true
						} else {
											dom[key]["block"] = false
						}
						if element[0] == "/" {
											// *** closing html tag
											dom[key]["opening"] = false
											dom[key]["parent"] = end(level)
											level = level[:len(level)-1]
											dom[key]["hide"] = dom[dom[dom[key]["parent"]]["parent"]]["hide"]
											dom[key]["fontname"] = dom[dom[dom[key]["parent"]]["parent"]]["fontname"]
											dom[key]["fontstyle"] = dom[dom[dom[key]["parent"]]["parent"]]["fontstyle"]
											dom[key]["fontsize"] = dom[dom[dom[key]["parent"]]["parent"]]["fontsize"]
											dom[key]["font-stretch"] = dom[dom[dom[key]["parent"]]["parent"]]["font-stretch"]
											dom[key]["letter-spacing"] = dom[dom[dom[key]["parent"]]["parent"]]["letter-spacing"]
											dom[key]["stroke"] = dom[dom[dom[key]["parent"]]["parent"]]["stroke"]
											dom[key]["fill"] = dom[dom[dom[key]["parent"]]["parent"]]["fill"]
											dom[key]["clip"] = dom[dom[dom[key]["parent"]]["parent"]]["clip"]
											dom[key]["line-height"] = dom[dom[dom[key]["parent"]]["parent"]]["line-height"]
											dom[key]["bgcolor"] = dom[dom[dom[key]["parent"]]["parent"]]["bgcolor"]
											dom[key]["fgcolor"] = dom[dom[dom[key]["parent"]]["parent"]]["fgcolor"]
											dom[key]["strokecolor"] = dom[dom[dom[key]["parent"]]["parent"]]["strokecolor"]
											dom[key]["align"] = dom[dom[dom[key]["parent"]]["parent"]]["align"]
											dom[key]["text-transform"] = dom[dom[dom[key]["parent"]]["parent"]]["text-transform"]
											dom[key]["dir"] = dom[dom[dom[key]["parent"]]["parent"]]["dir"]
											if dom[dom[dom[key]["parent"]]["parent"]]["listtype"] != nil {
																	dom[key]["listtype"] = dom[dom[dom[key]["parent"]]["parent"]]["listtype"]
											}
											// set the number of columns in table tag
											if dom[key]["value"] == "tr" && !dom[dom[dom[key]["parent"]]["parent"]]["cols"] != nil {
																	dom[dom[dom[key]["parent"]]["parent"]]["cols"] = dom[dom[key]["parent"]]["cols"]
											}
											if dom[key]["value"] == "td" || dom[key]["value"] == "th" {
																	dom[dom[key]["parent"]]["content"] = csstagarray
																	for i = dom[key]["parent"] + 1;i < key;i++ {
																		dom[dom[key]["parent"]]["content"] += stripslashes(a[dom[i]["elkey"]])
																	}
																	key = i
																	// mark nested tables
																	dom[dom[key]["parent"]]["content"] = strings.ReplaceAll(dom[dom[key]["parent"]]["content"], "<table", "<table nested="true"")
																	// remove thead sections from nested tables
																	dom[dom[key]["parent"]]["content"] = strings.ReplaceAll(dom[dom[key]["parent"]]["content"], "<thead>", "")
																	dom[dom[key]["parent"]]["content"] = strings.ReplaceAll(dom[dom[key]["parent"]]["content"], "</thead>", "")
											}
											// store header rows on a new table
											if dom[key]["value"] == "tr" && !Empty(dom[dom[key]["parent"]]["thead"]) && dom[dom[key]["parent"]]["thead"] == true {
																	if empty_string(dom[dom[dom[key]["parent"]]["parent"]]["thead"]) {
																								dom[dom[dom[key]["parent"]]["parent"]]["thead"] = csstagarray + a[dom[dom[dom[key]["parent"]]["parent"]]["elkey"]]
																	}
																	for i = dom[key]["parent"];i <= key;i++ {
																		dom[dom[dom[key]["parent"]]["parent"]]["thead"] += a[dom[i]["elkey"]]
																	}
																	if !dom[dom[key]["parent"]]["attribute"] != nil {
																								dom[dom[key]["parent"]]["attribute"] = []interface{}{
																								}
																	}
																	// header elements must be always contained in a single page
																	dom[dom[key]["parent"]]["attribute"]["nobr"] = "true"
											}
											if dom[key]["value"] == "table" && !empty_string(dom[dom[key]["parent"]]["thead"]) {
																	// remove the nobr attributes from the table header
																	dom[dom[key]["parent"]]["thead"] = strings.ReplaceAll(dom[dom[key]["parent"]]["thead"], " nobr="true"", "")
																	dom[dom[key]["parent"]]["thead"] += "</tablehead>"
											}
						} else {
											// *** opening or self-closing html tag
											dom[key]["opening"] = true
											dom[key]["parent"] = end(level)
											if Substr(&ParamsSubstr{s: element, start: -1, length: 1}) == "/" || slices.Contains(selfclosingtags, dom[key]["value"]) {
																	// self-closing tag
																	dom[key]["self"] = true
											} else {
																	// opening tag
																	level = append(level, key)
																	dom[key]["self"] = false
											}
											// copy some values from parent
											parentkey = 0
											if key > 0 {
																	parentkey = dom[key]["parent"]
																	dom[key]["hide"] = dom[parentkey]["hide"]
																	dom[key]["fontname"] = dom[parentkey]["fontname"]
																	dom[key]["fontstyle"] = dom[parentkey]["fontstyle"]
																	dom[key]["fontsize"] = dom[parentkey]["fontsize"]
																	dom[key]["font-stretch"] = dom[parentkey]["font-stretch"]
																	dom[key]["letter-spacing"] = dom[parentkey]["letter-spacing"]
																	dom[key]["stroke"] = dom[parentkey]["stroke"]
																	dom[key]["fill"] = dom[parentkey]["fill"]
																	dom[key]["clip"] = dom[parentkey]["clip"]
																	dom[key]["line-height"] = dom[parentkey]["line-height"]
																	dom[key]["bgcolor"] = dom[parentkey]["bgcolor"]
																	dom[key]["fgcolor"] = dom[parentkey]["fgcolor"]
																	dom[key]["strokecolor"] = dom[parentkey]["strokecolor"]
																	dom[key]["align"] = dom[parentkey]["align"]
																	dom[key]["listtype"] = dom[parentkey]["listtype"]
																	dom[key]["text-indent"] = dom[parentkey]["text-indent"]
																	dom[key]["text-transform"] = dom[parentkey]["text-transform"]
																	dom[key]["border"] = []interface{}{
																	}
																	dom[key]["dir"] = dom[parentkey]["dir"]
											}
											// get attributes
											preg_match_all("/([^=\s]*)[\s]*=[\s]*"([^"]*)"/", element, attr_array, PREG_PATTERN_ORDER)
											dom[key]["attribute"] = []interface{}{
											}
											// reset attribute array
											for id, name := range attr_array[1] {
												dom[key]["attribute"][strings.ToLower(name)] = attr_array[2][id]
											}
											if !Empty(css) {
																	// merge CSS style to current style
																	list(dom[key]["csssel"], dom[key]["cssdata"]) = getCSSdataArray(dom, key, css)
																	dom[key]["attribute"]["style"] = getTagStyleFromCSSarray(dom[key]["cssdata"])
											}
											// split style attributes
											if dom[key]["attribute"]["style"] != nil && !Empty(dom[key]["attribute"]["style"]) {
																	// get style attributes
																	preg_match_all("/([^;:\s]*):([^;]*)/", dom[key]["attribute"]["style"], style_array, PREG_PATTERN_ORDER)
																	dom[key]["style"] = []interface{}{
																	}
																	// reset style attribute array
																	for id, name := range style_array[1] {
																		// in case of duplicate attribute the last replace the previous
																		dom[key]["style"][strings.ToLower(name)] = strings.TrimSpace(style_array[2][id])
																	}
																	// --- get some style attributes ---
																	// text direction
																	if dom[key]["style"]["direction"] != nil {
																								dom[key]["dir"] = dom[key]["style"]["direction"]
																	}
																	// display
																	if dom[key]["style"]["display"] != nil {
																								dom[key]["hide"] = strings.TrimSpace(strings.ToLower(dom[key]["style"]["display"])) == "none"
																	}
																	// font family
																	if dom[key]["style"]["font-family"] != nil {
																								dom[key]["fontname"] = t.GetFontFamilyName(dom[key]["style"]["font-family"])
																	}
																	// list-style-type
																	if dom[key]["style"]["list-style-type"] != nil {
																								dom[key]["listtype"] = strings.TrimSpace(strings.ToLower(dom[key]["style"]["list-style-type"]))
																								if dom[key]["listtype"] == "inherit" {
																																dom[key]["listtype"] = dom[parentkey]["listtype"]
																								}
																	}
																	// text-indent
																	if dom[key]["style"]["text-indent"] != nil {
																								dom[key]["text-indent"] = t.GetHTMLUnitToUnits(dom[key]["style"]["text-indent"])
																								if dom[key]["text-indent"] == "inherit" {
																																dom[key]["text-indent"] = dom[parentkey]["text-indent"]
																								}
																	}
																	// text-transform
																	if dom[key]["style"]["text-transform"] != nil {
																								dom[key]["text-transform"] = dom[key]["style"]["text-transform"]
																	}
																	// font size
																	if dom[key]["style"]["font-size"] != nil {
																								fsize = strings.TrimSpace(dom[key]["style"]["font-size"])
																								dom[key]["fontsize"] = t.GetHTMLFontUnits(fsize, dom[0]["fontsize"], dom[parentkey]["fontsize"], "pt")
																	}
																	// font-stretch
																	if dom[key]["style"]["font-stretch"] != nil {
																								dom[key]["font-stretch"] = t.getCSSFontStretching(dom[key]["style"]["font-stretch"], dom[parentkey]["font-stretch"])
																	}
																	// letter-spacing
																	if dom[key]["style"]["letter-spacing"] != nil {
																								dom[key]["letter-spacing"] = t.getCSSFontSpacing(dom[key]["style"]["letter-spacing"], dom[parentkey]["letter-spacing"])
																	}
																	// line-height (internally is the cell height ratio)
																	if dom[key]["style"]["line-height"] != nil {
																								lineheight = strings.TrimSpace(dom[key]["style"]["line-height"])
																								switch lineheight {
																								case "normal":
																									{
																									dom[key]["line-height"] = dom[0]["line-height"]
																									break
																									}
																								case "inherit":
																									{
																									dom[key]["line-height"] = dom[parentkey]["line-height"]
																								default:
																								}
																	}
																	// font style
																	if dom[key]["style"]["font-weight"] != nil {
																								if strings.ToLower(dom[key]["style"]["font-weight"][0]) == "n" {
																																if strings.Index(dom[key]["fontstyle"], "B") != false {
																																									dom[key]["fontstyle"] = strings.ReplaceAll(dom[key]["fontstyle"], "B", "")
																																}
																								} else if strings.ToLower(dom[key]["style"]["font-weight"][0]) == "b" {
																																dom[key]["fontstyle"] += "B"
																								}
																	}
																	if dom[key]["style"]["font-style"] != nil && strings.ToLower(dom[key]["style"]["font-style"][0]) == "i" {
																								dom[key]["fontstyle"] += "I"
																	}
																	// font color
																	if dom[key]["style"]["color"] != nil && !empty_string(dom[key]["style"]["color"]) {
																								dom[key]["fgcolor"] = convertHTMLColorToDec(dom[key]["style"]["color"], t.spot_colors)
																	} else if dom[key]["value"] == "a" {
																								dom[key]["fgcolor"] = t.htmlLinkColorArray
																	}
																	// background color
																	if dom[key]["style"]["background-color"] != nil && !empty_string(dom[key]["style"]["background-color"]) {
																								dom[key]["bgcolor"] = convertHTMLColorToDec(dom[key]["style"]["background-color"], t.spot_colors)
																	}
																	// text-decoration
																	if dom[key]["style"]["text-decoration"] != nil {
																								decors = strings.Split(" ", strings.ToLower(dom[key]["style"]["text-decoration"]))
																								for _, dec := range decors {
																									dec = strings.TrimSpace(dec)
																									if !empty_string(dec) {
																																		if dec[0] == "u" {
																																												// underline
																																												dom[key]["fontstyle"] += "U"
																																		} else if dec[0] == "l" {
																																												// line-through
																																												dom[key]["fontstyle"] += "D"
																																		} else if dec[0] == "o" {
																																												// overline
																																												dom[key]["fontstyle"] += "O"
																																		}
																									}
																								}
																	} else if dom[key]["value"] == "a" {
																								dom[key]["fontstyle"] = t.htmlLinkFontStyle
																	}
																	// check for width attribute
																	if dom[key]["style"]["width"] != nil {
																								dom[key]["width"] = dom[key]["style"]["width"]
																	}
																	// check for height attribute
																	if dom[key]["style"]["height"] != nil {
																								dom[key]["height"] = dom[key]["style"]["height"]
																	}
																	// check for text alignment
																	if dom[key]["style"]["text-align"] != nil {
																								dom[key]["align"] = strings.ToUpper(dom[key]["style"]["text-align"][0])
																	}
																	// check for CSS border properties
																	if dom[key]["style"]["border"] != nil {
																								borderstyle = t.getCSSBorderStyle(dom[key]["style"]["border"])
																								if !Empty(borderstyle) {
																																dom[key]["border"]["LTRB"] = borderstyle
																								}
																	}
																	if dom[key]["style"]["border-color"] != nil {
																								brd_colors = Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\s]+/"), input: strings.TrimSpace(dom[key]["style"]["border-color"]).(string)})
																								if brd_colors[3] != nil {
																																dom[key]["border"]["L"]["color"] = convertHTMLColorToDec(brd_colors[3], t.spot_colors)
																								}
																								if brd_colors[1] != nil {
																																dom[key]["border"]["R"]["color"] = convertHTMLColorToDec(brd_colors[1], t.spot_colors)
																								}
																								if brd_colors[0] != nil {
																																dom[key]["border"]["T"]["color"] = convertHTMLColorToDec(brd_colors[0], t.spot_colors)
																								}
																								if brd_colors[2] != nil {
																																dom[key]["border"]["B"]["color"] = convertHTMLColorToDec(brd_colors[2], t.spot_colors)
																								}
																	}
																	if dom[key]["style"]["border-width"] != nil {
																								brd_widths = Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\s]+/"), input: strings.TrimSpace(dom[key]["style"]["border-width"]).(string)})
																								if brd_widths[3] != nil {
																																dom[key]["border"]["L"]["width"] = t.getCSSBorderWidth(brd_widths[3])
																								}
																								if brd_widths[1] != nil {
																																dom[key]["border"]["R"]["width"] = t.getCSSBorderWidth(brd_widths[1])
																								}
																								if brd_widths[0] != nil {
																																dom[key]["border"]["T"]["width"] = t.getCSSBorderWidth(brd_widths[0])
																								}
																								if brd_widths[2] != nil {
																																dom[key]["border"]["B"]["width"] = t.getCSSBorderWidth(brd_widths[2])
																								}
																	}
																	if dom[key]["style"]["border-style"] != nil {
																								brd_styles = Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\s]+/"), input: strings.TrimSpace(dom[key]["style"]["border-style"]).(string)})
																								if brd_styles[3] != nil && brd_styles[3] != "none" {
																																dom[key]["border"]["L"]["cap"] = "square"
																																dom[key]["border"]["L"]["join"] = "miter"
																																dom[key]["border"]["L"]["dash"] = t.getCSSBorderDashStyle(brd_styles[3])
																																if dom[key]["border"]["L"]["dash"] < 0 {
																																									dom[key]["border"]["L"] = []interface{}{
																																									}
																																}
																								}
																								if brd_styles[1] != nil {
																																dom[key]["border"]["R"]["cap"] = "square"
																																dom[key]["border"]["R"]["join"] = "miter"
																																dom[key]["border"]["R"]["dash"] = t.getCSSBorderDashStyle(brd_styles[1])
																																if dom[key]["border"]["R"]["dash"] < 0 {
																																									dom[key]["border"]["R"] = []interface{}{
																																									}
																																}
																								}
																								if brd_styles[0] != nil {
																																dom[key]["border"]["T"]["cap"] = "square"
																																dom[key]["border"]["T"]["join"] = "miter"
																																dom[key]["border"]["T"]["dash"] = t.getCSSBorderDashStyle(brd_styles[0])
																																if dom[key]["border"]["T"]["dash"] < 0 {
																																									dom[key]["border"]["T"] = []interface{}{
																																									}
																																}
																								}
																								if brd_styles[2] != nil {
																																dom[key]["border"]["B"]["cap"] = "square"
																																dom[key]["border"]["B"]["join"] = "miter"
																																dom[key]["border"]["B"]["dash"] = t.getCSSBorderDashStyle(brd_styles[2])
																																if dom[key]["border"]["B"]["dash"] < 0 {
																																									dom[key]["border"]["B"] = []interface{}{
																																									}
																																}
																								}
																	}
																	cellside = map[string]string{
																		"L": "left",
																		"R": "right",
																		"T": "top",
																		"B": "bottom",
																	}
																	for bsk, bsv := range cellside {
																		if dom[key]["style"]["border-" + bsv] != nil {
																										borderstyle = t.getCSSBorderStyle(dom[key]["style"]["border-" + bsv])
																										if !Empty(borderstyle) {
																																			dom[key]["border"][bsk] = borderstyle
																										}
																		}
																		if dom[key]["style"]["border-" + bsv + "-color"] != nil {
																										dom[key]["border"][bsk]["color"] = convertHTMLColorToDec(dom[key]["style"]["border-" + bsv + "-color"], t.spot_colors)
																		}
																		if dom[key]["style"]["border-" + bsv + "-width"] != nil {
																										dom[key]["border"][bsk]["width"] = t.getCSSBorderWidth(dom[key]["style"]["border-" + bsv + "-width"])
																		}
																		if dom[key]["style"]["border-" + bsv + "-style"] != nil {
																										dom[key]["border"][bsk]["dash"] = t.getCSSBorderDashStyle(dom[key]["style"]["border-" + bsv + "-style"])
																										if dom[key]["border"][bsk]["dash"] < 0 {
																																			dom[key]["border"][bsk] = []interface{}{
																																			}
																										}
																		}
																	}
																	// check for CSS padding properties
																	if dom[key]["style"]["padding"] != nil {
																								dom[key]["padding"] = t.GetCSSPadding(dom[key]["style"]["padding"])
																	} else {
																								dom[key]["padding"] = t.cell_padding
																	}
																	for psk, psv := range cellside {
																		if dom[key]["style"]["padding-" + psv] != nil {
																										dom[key]["padding"][psk] = t.GetHTMLUnitToUnits(dom[key]["style"]["padding-" + psv], 0, "px", false)
																		}
																	}
																	// check for CSS margin properties
																	if dom[key]["style"]["margin"] != nil {
																								dom[key]["margin"] = t.GetCSSMargin(dom[key]["style"]["margin"])
																	} else {
																								dom[key]["margin"] = t.cell_margin
																	}
																	for psk, psv := range cellside {
																		if dom[key]["style"]["margin-" + psv] != nil {
																										dom[key]["margin"][psk] = t.GetHTMLUnitToUnits(strings.ReplaceAll(dom[key]["style"]["margin-" + psv], "auto", "0"), 0, "px", false)
																		}
																	}
																	// check for CSS border-spacing properties
																	if dom[key]["style"]["border-spacing"] != nil {
																								dom[key]["border-spacing"] = t.GetCSSBorderMargin(dom[key]["style"]["border-spacing"])
																	}
																	// page-break-inside
																	if dom[key]["style"]["page-break-inside"] != nil && dom[key]["style"]["page-break-inside"] == "avoid" {
																								dom[key]["attribute"]["nobr"] = "true"
																	}
																	// page-break-before
																	if dom[key]["style"]["page-break-before"] != nil {
																								if dom[key]["style"]["page-break-before"] == "always" {
																																dom[key]["attribute"]["pagebreak"] = "true"
																								} else if dom[key]["style"]["page-break-before"] == "left" {
																																dom[key]["attribute"]["pagebreak"] = "left"
																								} else if dom[key]["style"]["page-break-before"] == "right" {
																																dom[key]["attribute"]["pagebreak"] = "right"
																								}
																	}
																	// page-break-after
																	if dom[key]["style"]["page-break-after"] != nil {
																								if dom[key]["style"]["page-break-after"] == "always" {
																																dom[key]["attribute"]["pagebreakafter"] = "true"
																								} else if dom[key]["style"]["page-break-after"] == "left" {
																																dom[key]["attribute"]["pagebreakafter"] = "left"
																								} else if dom[key]["style"]["page-break-after"] == "right" {
																																dom[key]["attribute"]["pagebreakafter"] = "right"
																								}
																	}
											}
											if dom[key]["attribute"]["display"] != nil {
																	dom[key]["hide"] = strings.TrimSpace(strings.ToLower(dom[key]["attribute"]["display"])) == "none"
											}
											if dom[key]["attribute"]["border"] != nil && dom[key]["attribute"]["border"] != 0 {
																	borderstyle = t.getCSSBorderStyle(dom[key]["attribute"]["border"] + " solid black")
																	if !Empty(borderstyle) {
																								dom[key]["border"]["LTRB"] = borderstyle
																	}
											}
											// check for font tag
											if dom[key]["value"] == "font" {
																	// font family
																	if dom[key]["attribute"]["face"] != nil {
																								dom[key]["fontname"] = t.GetFontFamilyName(dom[key]["attribute"]["face"])
																	}
																	// font size
																	if dom[key]["attribute"]["size"] != nil {
																								if key > 0 {
																																if dom[key]["attribute"]["size"][0] == "+" {
																																									dom[key]["fontsize"] = dom[dom[key]["parent"]]["fontsize"] + IntVal(Substr(&ParamsSubstr{s: dom[key]["attribute"]["size"], start: 1}))
																																} else if dom[key]["attribute"]["size"][0] == "-" {
																																									dom[key]["fontsize"] = dom[dom[key]["parent"]]["fontsize"] - IntVal(Substr(&ParamsSubstr{s: dom[key]["attribute"]["size"], start: 1}))
																																} else {
																																									dom[key]["fontsize"] = IntVal(dom[key]["attribute"]["size"])
																																}
																								} else {
																																dom[key]["fontsize"] = IntVal(dom[key]["attribute"]["size"])
																								}
																	}
											}
											// force natural alignment for lists
											if dom[key]["value"] == "ul" || dom[key]["value"] == "ol" || dom[key]["value"] == "dl" && !dom[key]["align"] != nil || empty_string(dom[key]["align"]) || dom[key]["align"] != "J" {
																	if t.rtl {
																								dom[key]["align"] = "R"
																	} else {
																								dom[key]["align"] = "L"
																	}
											}
											if dom[key]["value"] == "small" || dom[key]["value"] == "sup" || dom[key]["value"] == "sub" {
																	if !dom[key]["attribute"]["size"] != nil && !dom[key]["style"]["font-size"] != nil {
																								dom[key]["fontsize"] = dom[key]["fontsize"] * K_SMALL_RATIO
																	}
											}
											if dom[key]["value"] == "strong" || dom[key]["value"] == "b" {
																	dom[key]["fontstyle"] += "B"
											}
											if dom[key]["value"] == "em" || dom[key]["value"] == "i" {
																	dom[key]["fontstyle"] += "I"
											}
											if dom[key]["value"] == "u" {
																	dom[key]["fontstyle"] += "U"
											}
											if dom[key]["value"] == "del" || dom[key]["value"] == "s" || dom[key]["value"] == "strike" {
																	dom[key]["fontstyle"] += "D"
											}
											if !dom[key]["style"]["text-decoration"] != nil && dom[key]["value"] == "a" {
																	dom[key]["fontstyle"] = t.htmlLinkFontStyle
											}
											if dom[key]["value"] == "pre" || dom[key]["value"] == "tt" {
																	dom[key]["fontname"] = t.default_monospaced_font
											}
											if !Empty(dom[key]["value"]) && dom[key]["value"][0] == "h" && IntVal(dom[key]["value"][1]) > 0 && IntVal(dom[key]["value"][1]) < 7 {
																	// headings h1, h2, h3, h4, h5, h6
																	if !dom[key]["attribute"]["size"] != nil && !dom[key]["style"]["font-size"] != nil {
																								headsize = 4 - IntVal(dom[key]["value"][1]) * 2
																								dom[key]["fontsize"] = dom[0]["fontsize"] + headsize
																	}
																	if !dom[key]["style"]["font-weight"] != nil {
																								dom[key]["fontstyle"] += "B"
																	}
											}
											if dom[key]["value"] == "table" {
																	dom[key]["rows"] = 0
																	// number of rows
																	dom[key]["trids"] = []interface{}{
																	}
																	// IDs of TR elements
																	dom[key]["thead"] = ""
																	// table header rows
											}
											if dom[key]["value"] == "tr" {
																	dom[key]["cols"] = 0
																	if thead {
																								dom[key]["thead"] = true
																								// rows on thead block are printed as a separate table
																	} else {
																								dom[key]["thead"] = false
																								parent = dom[key]["parent"]
																								if !dom[parent]["rows"] != nil {
																																dom[parent]["rows"] = 0
																								}
																								// store the number of rows on table element
																								dom[parent]["rows"]++
																								if !dom[parent]["trids"] != nil {
																																dom[parent]["trids"] = []interface{}{
																																}
																								}
																								// store the TR elements IDs on table element
																								dom[parent]["trids"] = append(dom[parent]["trids"], key)
																	}
											}
											if dom[key]["value"] == "th" || dom[key]["value"] == "td" {
																	if dom[key]["attribute"]["colspan"] != nil {
																								colspan = IntVal(dom[key]["attribute"]["colspan"])
																	} else {
																								colspan = 1
																	}
																	dom[key]["attribute"]["colspan"] = colspan
																	dom[dom[key]["parent"]]["cols"] += colspan
											}
											// text direction
											if dom[key]["attribute"]["dir"] != nil {
																	dom[key]["dir"] = dom[key]["attribute"]["dir"]
											}
											// set foreground color attribute
											if dom[key]["attribute"]["color"] != nil && !empty_string(dom[key]["attribute"]["color"]) {
																	dom[key]["fgcolor"] = convertHTMLColorToDec(dom[key]["attribute"]["color"], t.spot_colors)
											} else if !dom[key]["style"]["color"] != nil && dom[key]["value"] == "a" {
																	dom[key]["fgcolor"] = t.htmlLinkColorArray
											}
											// set background color attribute
											if dom[key]["attribute"]["bgcolor"] != nil && !empty_string(dom[key]["attribute"]["bgcolor"]) {
																	dom[key]["bgcolor"] = convertHTMLColorToDec(dom[key]["attribute"]["bgcolor"], t.spot_colors)
											}
											// set stroke color attribute
											if dom[key]["attribute"]["strokecolor"] != nil && !empty_string(dom[key]["attribute"]["strokecolor"]) {
																	dom[key]["strokecolor"] = convertHTMLColorToDec(dom[key]["attribute"]["strokecolor"], t.spot_colors)
											}
											// check for width attribute
											if dom[key]["attribute"]["width"] != nil {
																	dom[key]["width"] = dom[key]["attribute"]["width"]
											}
											// check for height attribute
											if dom[key]["attribute"]["height"] != nil {
																	dom[key]["height"] = dom[key]["attribute"]["height"]
											}
											// check for text alignment
											if dom[key]["attribute"]["align"] != nil && !empty_string(dom[key]["attribute"]["align"]) && dom[key]["value"] != "img" {
																	dom[key]["align"] = strings.ToUpper(dom[key]["attribute"]["align"][0])
											}
											// check for text rendering mode (the following attributes do not exist in HTML)
											if dom[key]["attribute"]["stroke"] != nil {
																	// font stroke width
																	dom[key]["stroke"] = t.GetHTMLUnitToUnits(dom[key]["attribute"]["stroke"], dom[key]["fontsize"], "pt", true)
											}
											if dom[key]["attribute"]["fill"] != nil {
																	// font fill
																	if dom[key]["attribute"]["fill"] == "true" {
																								dom[key]["fill"] = true
																	} else {
																								dom[key]["fill"] = false
																	}
											}
											if dom[key]["attribute"]["clip"] != nil {
																	// clipping mode
																	if dom[key]["attribute"]["clip"] == "true" {
																								dom[key]["clip"] = true
																	} else {
																								dom[key]["clip"] = false
																	}
											}
						}
						// end opening tag
		} else {
						// text
						dom[key]["tag"] = false
						dom[key]["block"] = false
						dom[key]["parent"] = end(level)
						dom[key]["dir"] = dom[dom[key]["parent"]]["dir"]
						if !Empty(dom[dom[key]["parent"]]["text-transform"]) {
											// text-transform for unicode requires mb_convert_case (Multibyte String Functions)
											if function_exists("mb_convert_case") {
																	ttm = map[string]interface{}{
																		"capitalize": MB_CASE_TITLE,
																		"uppercase": MB_CASE_UPPER,
																		"lowercase": MB_CASE_LOWER,
																	}
																	if ttm[dom[dom[key]["parent"]]["text-transform"]] != nil {
																								element = mb_convert_case(element, ttm[dom[dom[key]["parent"]]["text-transform"]], t.encoding)
																	}
											} else if !t.isunicode {
																	switch dom[dom[key]["parent"]]["text-transform"] {
																	case "capitalize":
																		{
																		element = ucwords(strings.ToLower(element))
																		break
																		}
																	case "uppercase":
																		{
																		element = strings.ToUpper(element)
																		break
																		}
																	case "lowercase":
																		{
																		element = strings.ToLower(element)
																		break
																		}
																	}
											}
											element = preg_replace("/&NBSP;/i", "&nbsp;", element)
						}
						dom[key]["value"] = stripslashes(t.Unhtmlentities(element))
		}

		elkey++
		key++
	}

	return dom
}

func (t *TCPDF) getSpaceString() string {
		spacestr := Chr(32)
	if t.IsUnicodeFont() {
				spacestr = Chr(0) + Chr(32)
	}

	return spacestr
}

func (t *TCPDF) hashTCPDFtag(data string) string {
		return hash_hmac("sha256", data, t.hash_key, false)
}

func (t *TCPDF) SerializeTCPDFtag(method string, params interface{}) string {
		params = []any{}
	data := map[string]interface{}{
		"m": method,
		"p": params,
	}
	encoded := urlencode(json_encode(data))
	hash := t.hashTCPDFtag(encoded)
	return len(hash) + "+" + hash + "+" + encoded
}

func (t *TCPDF) unserializeTCPDFtag(data string) interface{} {
		hpos := strings.Index(data, "+")
	hlen := IntVal(Substr(&ParamsSubstr{s: data, start: 0, length: hpos}))
	hash := Substr(&ParamsSubstr{s: data, start: hpos + 1, length: hlen})
	encoded := Substr(&ParamsSubstr{s: data, start: hpos + 2 + hlen})
	if hash != t.hashTCPDFtag(encoded) {
				t.Error("Invalid parameters")
	}

	return json_decode(urldecode(encoded), true)
}

func (t *TCPDF) allowedTCPDFtag(method string) bool {
		if defined("K_ALLOWED_TCPDF_TAGS") {
				return strings.Index(K_ALLOWED_TCPDF_TAGS, "|" + method + "|") != false
	}

	return false
}

func (t *TCPDF) WriteHTMLCell(w float64, h float64, x float64, y float64, html string, border interface{}, ln float64, fill bool, reseth bool, align string, autopadding bool) {
		html = ""
	border = 0
	ln = 0
	fill = false
	reseth = true
	align = ""
	autopadding = true
	return t.MultiCell(w, h, html, border, align, fill, ln, x, y, reseth, 0, true, autopadding, 0, "T", false)
}

func (t *TCPDF) WriteHTML(html string, ln bool, fill bool, reseth bool, cell bool, align string) {
		var colspan float64
	var endlinepos interface{}
	var npak float64
	var same_textdir bool
	var rsendx float64
	var tdborder float64
	var maxkk float64
	var pfontsize float64
	var nextstr interface{}
	var rsp string
	var rowspan float64
	var epsposend interface{}
	var lnstring float64
	var w float64
	var trsid interface{}
	var rskmax interface{}
	var replace interface{}
	var cxpos float64
	var nsmax float64
	var spacelen float64
	var fontstyle string
	var write_block bool
	var wadj float64
	var newx3 interface{}
	var pmatch string
	var pmid_b string
	var tmp_fontstyle string
	var trid float64
	var w_diff float64
	var xws float64
	var epsposbeg interface{}
	var tw float64
	var tstart interface{}
	var xmatches *[]interface{}
	var current_line_align_data []float64
	var tend interface{}
	var imgw interface{}
	var firstblock bool
	var i float64
	var cell_content float64
	var newpmid string
	var pstart string
	var prev_numpages float64
	var rsstartx float64
	var pmidtemp interface{}
	var matches *[]interface{}
	var opentagpos 
	var cellid interface{}
	var numblks interface{}
	var tmp_fontsize float64
	var textfill interface{}
	var xoffset float64
	var vkey interface{}
	var cellh float64
	var pmid_e string
	var one_space_width float64
	var pend string
	var pmid string
	var fontname interface{}
	var pre_y float64
	var tmp_thead string
	var pos2 float64
	var line_align_data []float64
	var strpiece *[]interface{}
	var pos1 interface{}
	var tmpx float64
	var spacewidth float64
	var autolinebreak bool
	var cellw float64
	var hrefcolor string
	var table_width float64
	var prev_epsposbeg float64
	var tmp_fontname interface{}
	var spacewidthu float64
	var midpos float64
	var pask float64
	var dl float64
	var newx2 interface{}
	var x_diff float64
	var strrest string
	var pfontascent interface{}
	var prevLastH float64
	var pos float64
	var neww interface{}
	var t_x float64
	var nkey float64
	var tmpcw float64
	var parentid float64
	var table_el float64
	var cellspacing float64
	var osw float64
	var pfontname interface{}
	var table_min_column_width float64
	var offset float64
	var fontascent float64
	var pagebuff interface{}
	var table_colwidths float64
	var rs interface{}
	var wtmp float64
	var newx interface{}
	var spacestr interface{}
	var linew float64
	var textclip interface{}
	var fontdescent float64
	var cwa float64
	var crclpd interface{}
	var pfontstyle string
	var linebeg interface{}
	var no float64
	var next_pask float64
	var try interface{}
	var lsp string
	var newx1 interface{}
	var kk float64
	var fontsize float64
	var lmpos float64
	var currentxpos float64
	var wfill bool
	var prelen interface{}
	var current_cell_padding map[string]interface{}
	var colid float64
	var tmp_cellspacing float64
	var revshift float64
	var trwsp float64
	var rsk float64
	var table_columns_width float64
	var pfontdescent float64
	var mdiff float64
	var hidden_node_key float64
	var spacew float64
	var textpos float64
	var old_cell_padding map[string]float64
	var pmid_m string
	var strcount float64
	var postlen interface{}
	var clsp interface{}
	var pbrk interface{}
	var trx string
	var strlinelen float64
	var stroffset interface{}
	var imgh float64
	var startlinepos 
	var isRTLString bool
	var old_bordermrk 
	var tagtype float64
	var cellspacingx float64
	var hrefstyle float64
	var ns float64
	var textstroke interface{}
	ln = true
	fill = false
	reseth = false
	cell = false
	align = ""
	gvars := t.getGraphicVars()
	// store current values

	prev_cell_margin := t.cell_margin
	prev_cell_padding := t.cell_padding
	prevPage := t.page
	prevlMargin := t.lMargin
	prevrMargin := t.rMargin
	curfontname := t.fontFamily
	curfontstyle := t.fontStyle
	curfontsize := t.fontSizePt
	curfontascent := t.GetFontAscent(curfontname, curfontstyle, curfontsize)
	curfontdescent := t.GetFontDescent(curfontname, curfontstyle, curfontsize)
	curfontstretcing := t.font_stretching
	curfonttracking := t.font_spacing
	t.newline = true
	newline := true
	startlinepage := t.page
	minstartliney := t.y
	maxbottomliney := 0
	startlinex := t.x
	startliney := t.y
	yshift := 0
	loop := 0
	curpos := 0
	this_method_vars := []interface{}{
	}
	undo := false
	fontaligned := false
	reverse_dir := false
	// true when the text direction is reversed

	t.premode = false
	if t.inxobj {
				// we are inside an XObject template
				pask = len(t.xobjects[t.xobjid]["annotations"])
	} else if t.pageAnnots[t.page] != nil {
				pask = len(t.pageAnnots[t.page])
	} else {
				pask = 0
	}

	if t.inxobj {
				// we are inside an XObject template
				startlinepos = len(t.xobjects[t.xobjid]["outdata"])
	} else if !t.inFooter {
				if t.footerlen[t.page] != nil {
								t.footerpos[t.page] = t.pagelen[t.page] - t.footerlen[t.page]
				} else {
								t.footerpos[t.page] = t.pagelen[t.page]
				}
				startlinepos = t.footerpos[t.page]
	} else {
				// we are inside the footer
				startlinepos = t.pagelen[t.page]
	}

	lalign := align
	plalign := align
	if t.rtl {
				w = t.x - t.lMargin
	} else {
				w = t.w - t.rMargin - t.x
	}

	w -= t.cell_padding["L"] + t.cell_padding["R"]
	if cell {
				if t.rtl {
								t.x -= t.cell_padding["R"]
								t.lMargin += t.cell_padding["L"]
				} else {
								t.x += t.cell_padding["L"]
								t.rMargin += t.cell_padding["R"]
				}
	}

	if t.customlistindent >= 0 {
				t.listindent = t.customlistindent
	} else {
				t.listindent = t.GetStringWidth("000000")
	}

	t.listindentlevel = 0
	// save previous states

	prev_cell_height_ratio := t.cell_height_ratio
	prev_listnum := t.listnum
	prev_listordered := t.listordered
	prev_listcount := t.listcount
	prev_lispacer := t.lispacer
	t.listnum = 0
	t.listordered = []interface{}{
	}
	t.listcount = []interface{}{
	}
	t.lispacer = ""
	if empty_string(t.lasth) || reseth {
				// reset row height
				t.ResetLastH()
	}

	dom := t.getHtmlDomArray(html)
	maxel := len(dom)
	key := 0
	for key < maxel {
		if dom[key]["tag"] && dom[key]["opening"] && dom[key]["hide"] {
						// store the node key
						hidden_node_key = key
						if dom[key]["self"] {
											// skip just this self-closing tag
											key++
						} else {
											// skip this and all children tags
											for key < maxel && !dom[key]["tag"] || dom[key]["opening"] || dom[key]["parent"] != hidden_node_key {
												// skip hidden objects
												key++
											}
											key++
						}
		}

		if key == maxel {
						break
		}

		if dom[key]["tag"] && dom[key]["attribute"]["pagebreak"] != nil {
						// check for pagebreak
						if dom[key]["attribute"]["pagebreak"] == "true" || dom[key]["attribute"]["pagebreak"] == "left" || dom[key]["attribute"]["pagebreak"] == "right" {
											// add a page (or trig AcceptPageBreak() for multicolumn mode)
											t.checkPageBreak(t.pageBreakTrigger + 1)
											t.htmlvspace = t.pageBreakTrigger + 1
						}
						if dom[key]["attribute"]["pagebreak"] == "left" && !t.rtl && t.page % 2 == 0 || t.rtl && t.page % 2 != 0 || dom[key]["attribute"]["pagebreak"] == "right" && !t.rtl && t.page % 2 != 0 || t.rtl && t.page % 2 == 0 {
											// add a page (or trig AcceptPageBreak() for multicolumn mode)
											t.checkPageBreak(t.pageBreakTrigger + 1)
											t.htmlvspace = t.pageBreakTrigger + 1
						}
		}

		if dom[key]["tag"] && dom[key]["opening"] && dom[key]["attribute"]["nobr"] != nil && dom[key]["attribute"]["nobr"] == "true" {
						if dom[dom[key]["parent"]]["attribute"]["nobr"] != nil && dom[dom[key]["parent"]]["attribute"]["nobr"] == "true" {
											dom[key]["attribute"]["nobr"] = false
						} else {
											// store current object
											t.StartTransaction()
											// save this method vars
											this_method_vars["html"] = html
											this_method_vars["ln"] = ln
											this_method_vars["fill"] = fill
											this_method_vars["reseth"] = reseth
											this_method_vars["cell"] = cell
											this_method_vars["align"] = align
											this_method_vars["gvars"] = gvars
											this_method_vars["prevPage"] = prevPage
											this_method_vars["prev_cell_margin"] = prev_cell_margin
											this_method_vars["prev_cell_padding"] = prev_cell_padding
											this_method_vars["prevlMargin"] = prevlMargin
											this_method_vars["prevrMargin"] = prevrMargin
											this_method_vars["curfontname"] = curfontname
											this_method_vars["curfontstyle"] = curfontstyle
											this_method_vars["curfontsize"] = curfontsize
											this_method_vars["curfontascent"] = curfontascent
											this_method_vars["curfontdescent"] = curfontdescent
											this_method_vars["curfontstretcing"] = curfontstretcing
											this_method_vars["curfonttracking"] = curfonttracking
											this_method_vars["minstartliney"] = minstartliney
											this_method_vars["maxbottomliney"] = maxbottomliney
											this_method_vars["yshift"] = yshift
											this_method_vars["startlinepage"] = startlinepage
											this_method_vars["startlinepos"] = startlinepos
											this_method_vars["startlinex"] = startlinex
											this_method_vars["startliney"] = startliney
											this_method_vars["newline"] = newline
											this_method_vars["loop"] = loop
											this_method_vars["curpos"] = curpos
											this_method_vars["pask"] = pask
											this_method_vars["lalign"] = lalign
											this_method_vars["plalign"] = plalign
											this_method_vars["w"] = w
											this_method_vars["prev_cell_height_ratio"] = prev_cell_height_ratio
											this_method_vars["prev_listnum"] = prev_listnum
											this_method_vars["prev_listordered"] = prev_listordered
											this_method_vars["prev_listcount"] = prev_listcount
											this_method_vars["prev_lispacer"] = prev_lispacer
											this_method_vars["fontaligned"] = fontaligned
											this_method_vars["key"] = key
											this_method_vars["dom"] = dom
						}
		}

		// print THEAD block

		if dom[key]["value"] == "tr" && dom[key]["thead"] != nil && dom[key]["thead"] {
						if dom[key]["parent"] != nil && dom[dom[key]["parent"]]["thead"] != nil && !empty_string(dom[dom[key]["parent"]]["thead"]) {
											t.inthead = true
											// print table header (thead)
											t.WriteHTML(t.thead, false, false, false, false, "")
											// check if we are on a new page or on a new column
											if t.y < t.start_transaction_y || t.checkPageBreak(t.lasth, "", false) {
																	// we are on a new page or on a new column and the total object height is less than the available vertical space.
																	// restore previous object
																	t.RollbackTransaction(true)
																	// restore previous values
																	for vkey, vval := range this_method_vars {
																		vkey = vval
																	}
																	// disable table header
																	tmp_thead = t.thead
																	t.thead = ""
																	// add a page (or trig AcceptPageBreak() for multicolumn mode)
																	pre_y = t.y
																	if !t.checkPageBreak(t.pageBreakTrigger + 1) && t.y < pre_y {
																								// fix for multicolumn mode
																								startliney = t.y
																	}
																	t.start_transaction_page = t.page
																	t.start_transaction_y = t.y
																	// restore table header
																	t.thead = tmp_thead
																	// fix table border properties
																	if dom[dom[key]["parent"]]["attribute"]["cellspacing"] != nil {
																								tmp_cellspacing = t.GetHTMLUnitToUnits(dom[dom[key]["parent"]]["attribute"]["cellspacing"], 1, "px")
																	} else if dom[dom[key]["parent"]]["border-spacing"] != nil {
																								tmp_cellspacing = dom[dom[key]["parent"]]["border-spacing"]["V"]
																	} else {
																								tmp_cellspacing = 0
																	}
																	dom[dom[key]["parent"]]["borderposition"]["page"] = t.page
																	dom[dom[key]["parent"]]["borderposition"]["column"] = t.current_column
																	dom[dom[key]["parent"]]["borderposition"]["y"] = t.y + tmp_cellspacing
																	xoffset = t.x - dom[dom[key]["parent"]]["borderposition"]["x"]
																	dom[dom[key]["parent"]]["borderposition"]["x"] += xoffset
																	dom[dom[key]["parent"]]["borderposition"]["xmax"] += xoffset
																	// print table header (thead)
																	t.WriteHTML(t.thead, false, false, false, false, "")
											}
						}
						// move $key index forward to skip THEAD block
						for key < maxel && !dom[key]["tag"] && dom[key]["opening"] && dom[key]["value"] == "tr" && !dom[key]["thead"] != nil || !dom[key]["thead"] || dom[key]["tag"] && !dom[key]["opening"] && dom[key]["value"] == "table" {
							key++
						}
		}

		if dom[key]["tag"] || key == 0 {
						if dom[key]["value"] == "table" || dom[key]["value"] == "tr" && dom[key]["align"] != nil {
											dom[key]["align"] = ternary(t.rtl,"R","L")
						}
						// vertically align image in line
						if !t.newline && dom[key]["value"] == "img" && dom[key]["height"] != nil && dom[key]["height"] > 0 {
											// get image height
											imgh = t.GetHTMLUnitToUnits(dom[key]["height"], dom[key]["fontsize"] / t.k, "px")
											autolinebreak = false
											if !Empty(dom[key]["width"]) {
																	imgw = t.GetHTMLUnitToUnits(dom[key]["width"], dom[key]["fontsize"] / t.k, "px", false)
																	if imgw <= t.w - t.lMargin - t.rMargin - t.cell_padding["L"] - t.cell_padding["R"] && t.rtl && t.x - imgw < t.lMargin + t.cell_padding["L"] || !t.rtl && t.x + imgw > t.w - t.rMargin - t.cell_padding["R"] {
																								// add automatic line break
																								autolinebreak = true
																								t.Ln("", cell)
																								if !dom[key - 1]["tag"] && dom[key - 1]["value"] == " " {
																																// go back to evaluate this line break
																																key--
																								}
																	}
											}
											if !autolinebreak {
																	if t.inPageBody() {
																								pre_y = t.y
																								// check for page break
																								if !t.checkPageBreak(imgh) && t.y < pre_y {
																																// fix for multicolumn mode
																																startliney = t.y
																								}
																	}
																	if t.page > startlinepage {
																								// fix line splitted over two pages
																								if t.footerlen[startlinepage] != nil {
																																curpos = t.pagelen[startlinepage] - t.footerlen[startlinepage]
																								}
																								// line to be moved one page forward
																								pagebuff = t.getPageBuffer(startlinepage)
																								linebeg = Substr(&ParamsSubstr{s: pagebuff, start: startlinepos, length: curpos - startlinepos})
																								tstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: startlinepos})
																								tend = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: curpos})
																								// remove line from previous page
																								t.setPageBuffer(startlinepage, tstart + "" + tend)
																								pagebuff = t.getPageBuffer(t.page)
																								tstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: t.cntmrk[t.page]})
																								tend = Substr(&ParamsSubstr{s: pagebuff, start: t.cntmrk[t.page]})
																								// add line start to current page
																								yshift = minstartliney - t.y
																								if fontaligned {
																																yshift += curfontsize / t.k
																								}
																								try = fmt.Sprintf("1 0 0 1 0 %f cm", yshift * t.k)
																								t.setPageBuffer(t.page, tstart + "\nq\n" + try + "\n" + linebeg + "\nQ\n" + tend)
																								// shift the annotations and links
																								if t.pageAnnots[t.page] != nil {
																																next_pask = len(t.pageAnnots[t.page])
																								} else {
																																next_pask = 0
																								}
																								if t.pageAnnots[startlinepage] != nil {
																																for pak, pac := range t.pageAnnots[startlinepage] {
																																	if pak >= pask {
																																											t.pageAnnots[t.page] = append(t.pageAnnots[t.page], pac...)
																																											delete(t.pageAnnots, startlinepage][pak)
																																											npak = len(t.pageAnnots[t.page]) - 1
																																											t.pageAnnots[t.page][npak]["y"] -= yshift
																																	}
																																}
																								}
																								pask = next_pask
																								startlinepos = t.cntmrk[t.page]
																								startlinepage = t.page
																								startliney = t.y
																								t.newline = false
																	}
																	t.y += t.GetCellHeight(curfontsize / t.k) - curfontdescent * t.cell_height_ratio - imgh
																	minstartliney = min(t.y, minstartliney)
																	maxbottomliney = startliney + t.GetCellHeight(curfontsize / t.k)
											}
						} else if dom[key]["fontname"] != nil || dom[key]["fontstyle"] != nil || dom[key]["fontsize"] != nil || dom[key]["line-height"] != nil {
											// account for different font size
											pfontname = curfontname
											pfontstyle = curfontstyle
											pfontsize = curfontsize
											fontname = ternary(dom[key]["fontname"] != nil,dom[key]["fontname"],curfontname)
											fontstyle = ternary(dom[key]["fontstyle"] != nil,dom[key]["fontstyle"],curfontstyle)
											fontsize = ternary(dom[key]["fontsize"] != nil,dom[key]["fontsize"],curfontsize)
											fontascent = t.GetFontAscent(fontname, fontstyle, fontsize)
											fontdescent = t.GetFontDescent(fontname, fontstyle, fontsize)
											if fontname != curfontname || fontstyle != curfontstyle || fontsize != curfontsize || t.cell_height_ratio != dom[key]["line-height"] || dom[key]["tag"] && dom[key]["opening"] && dom[key]["value"] == "li" {
																	if key < maxel - 1 && dom[key]["tag"] && dom[key]["opening"] && dom[key]["value"] == "li" || t.cell_height_ratio != dom[key]["line-height"] || !t.newline && is_numeric(fontsize) && is_numeric(curfontsize) && fontsize >= 0 && curfontsize >= 0 && fontsize != curfontsize || fontstyle != curfontstyle || fontname != curfontname {
																								if t.page > startlinepage {
																																// fix lines splitted over two pages
																																if t.footerlen[startlinepage] != nil {
																																									curpos = t.pagelen[startlinepage] - t.footerlen[startlinepage]
																																}
																																// line to be moved one page forward
																																pagebuff = t.getPageBuffer(startlinepage)
																																linebeg = Substr(&ParamsSubstr{s: pagebuff, start: startlinepos, length: curpos - startlinepos})
																																tstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: startlinepos})
																																tend = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: curpos})
																																// remove line start from previous page
																																t.setPageBuffer(startlinepage, tstart + "" + tend)
																																pagebuff = t.getPageBuffer(t.page)
																																tstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: t.cntmrk[t.page]})
																																tend = Substr(&ParamsSubstr{s: pagebuff, start: t.cntmrk[t.page]})
																																// add line start to current page
																																yshift = minstartliney - t.y
																																try = fmt.Sprintf("1 0 0 1 0 %f cm", yshift * t.k)
																																t.setPageBuffer(t.page, tstart + "\nq\n" + try + "\n" + linebeg + "\nQ\n" + tend)
																																// shift the annotations and links
																																if t.pageAnnots[t.page] != nil {
																																									next_pask = len(t.pageAnnots[t.page])
																																} else {
																																									next_pask = 0
																																}
																																if t.pageAnnots[startlinepage] != nil {
																																									for pak, pac := range t.pageAnnots[startlinepage] {
																																										if pak >= pask {
																																																					t.pageAnnots[t.page] = append(t.pageAnnots[t.page], pac...)
																																																					delete(t.pageAnnots, startlinepage][pak)
																																																					npak = len(t.pageAnnots[t.page]) - 1
																																																					t.pageAnnots[t.page][npak]["y"] -= yshift
																																										}
																																									}
																																}
																																pask = next_pask
																																startlinepos = t.cntmrk[t.page]
																																startlinepage = t.page
																																startliney = t.y
																								}
																								if !dom[key]["line-height"] != nil {
																																dom[key]["line-height"] = t.cell_height_ratio
																								}
																								if !dom[key]["block"] {
																																if !dom[key + 1] != nil && dom[key + 1]["tag"] && !dom[key + 1]["opening"] && dom[key + 1]["value"] != "li" && dom[key]["tag"] && !dom[key]["opening"] {
																																									t.y += curfontsize * t.cell_height_ratio - fontsize * dom[key]["line-height"] / t.k + curfontascent - fontascent - curfontdescent + fontdescent / 2
																																}
																																if dom[key]["value"] != "sup" && dom[key]["value"] != "sub" {
																																									current_line_align_data = []float64{
																																										key,
																																										minstartliney,
																																										maxbottomliney,
																																									}
																																									if line_align_data != nil && line_align_data[0] == key - 1 || line_align_data[0] == key - 2 && dom[key - 1] != nil && PregMatch(&ParamsPregMatch{Pattern: `^([\s]+)$`, Input: dom[key - 1]["value"]}) > 0 {
																																																			minstartliney = min(t.y, line_align_data[1])
																																																			maxbottomliney = max(t.y + t.GetCellHeight(fontsize / t.k), line_align_data[2])
																																									} else {
																																																			minstartliney = min(t.y, minstartliney)
																																																			maxbottomliney = max(t.y + t.GetCellHeight(fontsize / t.k), maxbottomliney)
																																									}
																																									line_align_data = current_line_align_data
																																}
																								}
																								t.cell_height_ratio = dom[key]["line-height"]
																								fontaligned = true
																	}
																	t.SetFont(fontname, fontstyle, fontsize)
																	// reset row height
																	t.ResetLastH()
																	curfontname = fontname
																	curfontstyle = fontstyle
																	curfontsize = fontsize
																	curfontascent = fontascent
																	curfontdescent = fontdescent
											}
						}
						// set text rendering mode
						textstroke = ternary(dom[key]["stroke"] != nil,dom[key]["stroke"],t.textstrokewidth)
						textfill = ternary(dom[key]["fill"] != nil,dom[key]["fill"],t.textrendermode % 2 == 0)
						textclip = ternary(dom[key]["clip"] != nil,dom[key]["clip"],t.textrendermode > 3)
						t.SetTextRenderingMode(textstroke, textfill, textclip)
						if dom[key]["font-stretch"] != nil && dom[key]["font-stretch"] != false {
											t.SetFontStretching(dom[key]["font-stretch"])
						}
						if dom[key]["letter-spacing"] != nil && dom[key]["letter-spacing"] != false {
											t.SetFontSpacing(dom[key]["letter-spacing"])
						}
						if plalign == "J" && dom[key]["block"] {
											plalign = ""
						}
						// get current position on page buffer
						curpos = t.pagelen[startlinepage]
						if dom[key]["bgcolor"] != nil && dom[key]["bgcolor"] != false {
											t.SetFillColorArray(dom[key]["bgcolor"])
											wfill = true
						} else {
											wfill = fill | false
						}
						if dom[key]["fgcolor"] != nil && dom[key]["fgcolor"] != false {
											t.SetTextColorArray(dom[key]["fgcolor"])
						}
						if dom[key]["strokecolor"] != nil && dom[key]["strokecolor"] != false {
											t.SetDrawColorArray(dom[key]["strokecolor"])
						}
						if dom[key]["align"] != nil {
											lalign = dom[key]["align"]
						}
						if empty_string(lalign) {
											lalign = align
						}
		}

		// align lines

		if t.newline && len(dom[key]["value"]) > 0 && dom[key]["value"] != "td" && dom[key]["value"] != "th" {
						newline = true
						fontaligned = false
						// we are at the beginning of a new line
						if startlinex != nil {
											yshift = minstartliney - startliney
											if yshift > 0 || t.page > startlinepage {
																	yshift = 0
											}
											t_x = 0
											// the last line must be shifted to be aligned as requested
											linew = abs(t.endlinex - startlinex)
											if t.inxobj {
																	// we are inside an XObject template
																	pstart = Substr(&ParamsSubstr{s: t.xobjects[t.xobjid]["outdata"], start: 0, length: startlinepos})
																	if opentagpos != nil {
																								midpos = opentagpos
																	} else {
																								midpos = 0
																	}
																	if midpos > 0 {
																								pmid = Substr(&ParamsSubstr{s: t.xobjects[t.xobjid]["outdata"], start: startlinepos, length: midpos - startlinepos})
																								pend = Substr(&ParamsSubstr{s: t.xobjects[t.xobjid]["outdata"], start: midpos})
																	} else {
																								pmid = Substr(&ParamsSubstr{s: t.xobjects[t.xobjid]["outdata"], start: startlinepos})
																								pend = ""
																	}
											} else {
																	pstart = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: 0, length: startlinepos})
																	if opentagpos != nil && t.footerlen[startlinepage] != nil && !t.inFooter {
																								t.footerpos[startlinepage] = t.pagelen[startlinepage] - t.footerlen[startlinepage]
																								midpos = min(opentagpos, t.footerpos[startlinepage])
																	} else if opentagpos != nil {
																								midpos = opentagpos
																	} else if t.footerlen[startlinepage] != nil && !t.inFooter {
																								t.footerpos[startlinepage] = t.pagelen[startlinepage] - t.footerlen[startlinepage]
																								midpos = t.footerpos[startlinepage]
																	} else {
																								midpos = 0
																	}
																	if midpos > 0 {
																								pmid = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: startlinepos, length: midpos - startlinepos})
																								pend = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: midpos})
																	} else {
																								pmid = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: startlinepos})
																								pend = ""
																	}
											}
											if plalign == "C" || plalign == "J" || plalign == "R" && !t.rtl || plalign == "L" && t.rtl {
																	// calculate shifting amount
																	tw = w
																	if plalign == "J" && t.IsRTLTextDir() && t.num_columns > 1 {
																								tw += t.cell_padding["R"]
																	}
																	if t.lMargin != prevlMargin {
																								tw += prevlMargin - t.lMargin
																	}
																	if t.rMargin != prevrMargin {
																								tw += prevrMargin - t.rMargin
																	}
																	one_space_width = t.GetStringWidth(Chr(32))
																	no = 0
																	// number of spaces on a line contained on a single block
																	if t.IsRTLTextDir() {
																								// RTL
																								// remove left space if exist
																								pos1 = revstrpos(pmid, "[(")
																								if pos1 > 0 {
																																pos1 = IntVal(pos1)
																																if t.IsUnicodeFont() {
																																									pos2 = IntVal(revstrpos(pmid, "[(" + Chr(0) + Chr(32)))
																																									spacelen = 2
																																} else {
																																									pos2 = IntVal(revstrpos(pmid, "[(" + Chr(32)))
																																									spacelen = 1
																																}
																																if pos1 == pos2 {
																																									pmid = Substr(&ParamsSubstr{s: pmid, start: 0, length: pos1 + 2}) + Substr(&ParamsSubstr{s: pmid, start: pos1 + 2 + spacelen})
																																									if Substr(&ParamsSubstr{s: pmid, start: pos1, length: 4}) == "[()]" {
																																																			linew -= one_space_width
																																									} else if pos1 == strings.Index(pmid, "[(") {
																																																			no = 1
																																									}
																																}
																								}
																	} else {
																								// LTR
																								// remove right space if exist
																								pos1 = revstrpos(pmid, ")]")
																								if pos1 > 0 {
																																pos1 = IntVal(pos1)
																																if t.IsUnicodeFont() {
																																									pos2 = IntVal(revstrpos(pmid, Chr(0) + Chr(32) + ")]")) + 2
																																									spacelen = 2
																																} else {
																																									pos2 = IntVal(revstrpos(pmid, Chr(32) + ")]")) + 1
																																									spacelen = 1
																																}
																																if pos1 == pos2 {
																																									pmid = Substr(&ParamsSubstr{s: pmid, start: 0, length: pos1 - spacelen}) + Substr(&ParamsSubstr{s: pmid, start: pos1})
																																									linew -= one_space_width
																																}
																								}
																	}
																	mdiff = tw - linew
																	if plalign == "C" {
																								if t.rtl {
																																t_x = -mdiff / 2
																								} else {
																																t_x = mdiff / 2
																								}
																	} else if plalign == "R" {
																								// right alignment on LTR document
																								t_x = mdiff
																	} else if plalign == "L" {
																								// left alignment on RTL document
																								t_x = -mdiff
																	} else if plalign == "J" && plalign == lalign {
																								// Justification
																								if t.IsRTLTextDir() {
																																// align text on the left
																																t_x = -mdiff
																								}
																								ns = 0
																								// number of spaces
																								pmidtemp = pmid
																								// escape special characters
																								pmidtemp = preg_replace("/[\\\][\(]/x", "\\#!#OP#!#", pmidtemp)
																								pmidtemp = preg_replace("/[\\\][\)]/x", "\\#!#CP#!#", pmidtemp)
																								// search spaces
																								if preg_match_all("/\[\(([^\)]*)\)\]/x", pmidtemp, lnstring, PREG_PATTERN_ORDER) {
																																spacestr = t.getSpaceString()
																																maxkk = len(lnstring[1]) - 1
																																for kk = 0;kk <= maxkk;kk++ {
																																	// restore special characters
																																	lnstring[1][kk] = strings.ReplaceAll(lnstring[1][kk], "#!#OP#!#", "(")
																																	lnstring[1][kk] = strings.ReplaceAll(lnstring[1][kk], "#!#CP#!#", ")")
																																	// store number of spaces on the strings
																																	lnstring[2][kk] = substr_count(lnstring[1][kk], spacestr)
																																	// count total spaces on line
																																	ns += lnstring[2][kk]
																																	lnstring[3][kk] = ns
																																}
																																if ns == 0 {
																																									ns = 1
																																}
																																// calculate additional space to add to each existing space
																																spacewidth = mdiff / ns - no * t.k
																																if t.fontSize <= 0 {
																																									t.fontSize = 1
																																}
																																spacewidthu = -1000 * mdiff + ns + no * one_space_width / ns / t.fontSize
																																if t.font_spacing != 0 {
																																									// fixed spacing mode
																																									osw = -1000 * t.font_spacing / t.fontSize
																																									spacewidthu += osw
																																}
																																nsmax = ns
																																ns = 0
																																reset(lnstring)
																																offset = 0
																																strcount = 0
																																prev_epsposbeg = 0
																																textpos = 0
																																if t.IsRTLTextDir() {
																																									textpos = t.wPt
																																}
																																for PregMatch(&ParamsPregMatch{Pattern: `([0-9\.\+\-]*)[\s](Td|cm|m|l|c|re)[\s]`, Input: pmid, Matches: &strpiece, Flags: PREG_OFFSET_CAPTURE, Offset: offset}) == 1 {
																																	// check if we are inside a string section '[( ... )]'
																																	stroffset = strings.Index(pmid, "[(")
																																	if stroffset != false && stroffset <= strpiece[2][1] {
																																											// set offset to the end of string section
																																											offset = strings.Index(pmid, ")]")
																																											for offset != false && pmid[offset - 1] == "\\" {
																																												offset = strings.Index(pmid, ")]")
																																											}
																																											if offset == false {
																																																						t.Error("HTML Justification: malformed PDF code.")
																																											}
																																											continue
																																	}
																																	if t.IsRTLTextDir() {
																																											spacew = spacewidth * nsmax - ns
																																	} else {
																																											spacew = spacewidth * ns
																																	}
																																	offset = strpiece[2][1] + len(strpiece[2][0])
																																	epsposend = strings.Index(pmid, t.epsmarker + "Q")
																																	if epsposend != nil {
																																											epsposend += len(t.epsmarker + "Q")
																																											epsposbeg = strings.Index(pmid, "q" + t.epsmarker)
																																											if epsposbeg == nil {
																																																						epsposbeg = strings.Index(pmid, "q" + t.epsmarker)
																																																						prev_epsposbeg = epsposbeg
																																											}
																																											if epsposbeg > 0 && epsposend > 0 && offset > epsposbeg && offset < epsposend {
																																																						// shift EPS images
																																																						trx = fmt.Sprintf("1 0 0 1 %f 0 cm", spacew)
																																																						pmid_b = Substr(&ParamsSubstr{s: pmid, start: 0, length: epsposbeg})
																																																						pmid_m = Substr(&ParamsSubstr{s: pmid, start: epsposbeg, length: epsposend - epsposbeg})
																																																						pmid_e = Substr(&ParamsSubstr{s: pmid, start: epsposend})
																																																						pmid = pmid_b + "\nq\n" + trx + "\n" + pmid_m + "\nQ\n" + pmid_e
																																																						offset = epsposend
																																																						continue
																																											}
																																	}
																																	currentxpos = 0
																																	// shift blocks of code
																																	switch strpiece[2][0] {
																																	case "Td":
																																	case "cm":
																																	case "m":
																																	case "l":
																																		{
																																		// get current X position
																																		PregMatch(&ParamsPregMatch{Pattern: "/([0-9\.\+\-]*)[\s](" + strpiece[1][0] + ")[\s](" + strpiece[2][0] + ")([\s]*)/x", Input: pmid, Matches: &xmatches})
																																		if !xmatches[1] != nil {
																																													break
																																		}
																																		currentxpos = xmatches[1]
																																		textpos = currentxpos
																																		if strcount <= maxkk && strpiece[2][0] == "Td" {
																																													ns = lnstring[3][strcount]
																																													if t.IsRTLTextDir() {
																																																									spacew = spacewidth * nsmax - ns
																																													}
																																													strcount++
																																		}
																																		// justify block
																																		if PregMatch(&ParamsPregMatch{Pattern: "/([0-9\.\+\-]*)[\s](" + strpiece[1][0] + ")[\s](" + strpiece[2][0] + ")([\s]*)/x", Input: pmid, Matches: &pmatch}) == 1 {
																																													newpmid = fmt.Sprintf("%f", FloatVal(pmatch[1]) + spacew) + " " + pmatch[2] + " x*#!#*x" + pmatch[3] + pmatch[4]
																																													pmid = strings.ReplaceAll(pmid, pmatch[0], newpmid)
																																													pmatch = nil
																																		}
																																		break
																																		}
																																	case "re":
																																		{
																																		// justify block
																																		if !empty_string(t.lispacer) {
																																													t.lispacer = ""
																																													break
																																		}
																																		PregMatch(&ParamsPregMatch{Pattern: "/([0-9\.\+\-]*)[\s]([0-9\.\+\-]*)[\s]([0-9\.\+\-]*)[\s](" + strpiece[1][0] + ")[\s](re)([\s]*)/x", Input: pmid, Matches: &xmatches})
																																		if !xmatches[1] != nil {
																																													break
																																		}
																																		currentxpos = xmatches[1]
																																		x_diff = 0
																																		w_diff = 0
																																		if t.IsRTLTextDir() {
																																													// RTL
																																													if currentxpos < textpos {
																																																									x_diff = spacewidth * nsmax - lnstring[3][strcount]
																																																									w_diff = spacewidth * lnstring[2][strcount]
																																													} else {
																																																									if strcount > 0 {
																																																																						x_diff = spacewidth * nsmax - lnstring[3][strcount - 1]
																																																																						w_diff = spacewidth * lnstring[2][strcount - 1]
																																																									}
																																													}
																																		} else {
																																													// LTR
																																													if currentxpos > textpos {
																																																									if strcount > 0 {
																																																																						x_diff = spacewidth * lnstring[3][strcount - 1]
																																																									}
																																																									w_diff = spacewidth * lnstring[2][strcount]
																																													} else {
																																																									if strcount > 1 {
																																																																						x_diff = spacewidth * lnstring[3][strcount - 2]
																																																									}
																																																									if strcount > 0 {
																																																																						w_diff = spacewidth * lnstring[2][strcount - 1]
																																																									}
																																													}
																																		}
																																		if PregMatch(&ParamsPregMatch{Pattern: "/(" + xmatches[1] + ")[\s](" + xmatches[2] + ")[\s](" + xmatches[3] + ")[\s](" + strpiece[1][0] + ")[\s](re)([\s]*)/x", Input: pmid, Matches: &pmatch}) == 1 {
																																													newx = fmt.Sprintf("%f", FloatVal(pmatch[1]) + x_diff)
																																													neww = fmt.Sprintf("%f", FloatVal(pmatch[3]) + w_diff)
																																													newpmid = newx + " " + pmatch[2] + " " + neww + " " + pmatch[4] + " x*#!#*x" + pmatch[5] + pmatch[6]
																																													pmid = strings.ReplaceAll(pmid, pmatch[0], newpmid)
																																													pmatch = nil
																																		}
																																		break
																																		}
																																	case "c":
																																		{
																																		// get current X position
																																		PregMatch(&ParamsPregMatch{Pattern: "/([0-9\.\+\-]*)[\s]([0-9\.\+\-]*)[\s]([0-9\.\+\-]*)[\s]([0-9\.\+\-]*)[\s]([0-9\.\+\-]*)[\s](" + strpiece[1][0] + ")[\s](c)([\s]*)/x", Input: pmid, Matches: &xmatches})
																																		if !xmatches[1] != nil {
																																													break
																																		}
																																		currentxpos = xmatches[1]
																																		// justify block
																																		if PregMatch(&ParamsPregMatch{Pattern: "/(" + xmatches[1] + ")[\s](" + xmatches[2] + ")[\s](" + xmatches[3] + ")[\s](" + xmatches[4] + ")[\s](" + xmatches[5] + ")[\s](" + strpiece[1][0] + ")[\s](c)([\s]*)/x", Input: pmid, Matches: &pmatch}) == 1 {
																																													newx1 = fmt.Sprintf("%f", FloatVal(pmatch[1]) + spacew)
																																													newx2 = fmt.Sprintf("%f", FloatVal(pmatch[3]) + spacew)
																																													newx3 = fmt.Sprintf("%f", FloatVal(pmatch[5]) + spacew)
																																													newpmid = newx1 + " " + pmatch[2] + " " + newx2 + " " + pmatch[4] + " " + newx3 + " " + pmatch[6] + " x*#!#*x" + pmatch[7] + pmatch[8]
																																													pmid = strings.ReplaceAll(pmid, pmatch[0], newpmid)
																																													pmatch = nil
																																		}
																																		break
																																		}
																																	}
																																	// shift the annotations and links
																																	cxpos = currentxpos / t.k
																																	lmpos = t.lMargin + t.cell_padding["L"] + t.feps
																																	if t.inxobj {
																																											// we are inside an XObject template
																																											for pak, pac := range t.xobjects[t.xobjid]["annotations"] {
																																												if pac["y"] >= minstartliney && pac["x"] * t.k >= currentxpos - t.feps && pac["x"] * t.k <= currentxpos + t.feps {
																																																								if cxpos > lmpos {
																																																																					t.xobjects[t.xobjid]["annotations"][pak]["x"] += spacew / t.k
																																																																					t.xobjects[t.xobjid]["annotations"][pak]["w"] += spacewidth * pac["numspaces"] / t.k
																																																								} else {
																																																																					t.xobjects[t.xobjid]["annotations"][pak]["w"] += spacewidth * pac["numspaces"] / t.k
																																																								}
																																																								break
																																												}
																																											}
																																	} else if t.pageAnnots[t.page] != nil {
																																											for pak, pac := range t.pageAnnots[t.page] {
																																												if pac["y"] >= minstartliney && pac["x"] * t.k >= currentxpos - t.feps && pac["x"] * t.k <= currentxpos + t.feps {
																																																								if cxpos > lmpos {
																																																																					t.pageAnnots[t.page][pak]["x"] += spacew / t.k
																																																																					t.pageAnnots[t.page][pak]["w"] += spacewidth * pac["numspaces"] / t.k
																																																								} else {
																																																																					t.pageAnnots[t.page][pak]["w"] += spacewidth * pac["numspaces"] / t.k
																																																								}
																																																								break
																																												}
																																											}
																																	}
																																}
																																// end of while
																																// remove markers
																																pmid = strings.ReplaceAll(pmid, "x*#!#*x", "")
																																if t.IsUnicodeFont() {
																																									// multibyte characters
																																									spacew = spacewidthu
																																									if t.font_stretching != 100 {
																																																			// word spacing is affected by stretching
																																																			spacew /= t.font_stretching / 100
																																									}
																																									// escape special characters
																																									pos = 0
																																									pmid = preg_replace("/[\\\][\(]/x", "\\#!#OP#!#", pmid)
																																									pmid = preg_replace("/[\\\][\)]/x", "\\#!#CP#!#", pmid)
																																									if preg_match_all("/\[\(([^\)]*)\)\]/x", pmid, pamatch) > 0 {
																																																			for pk, pmatch := range pamatch[0] {
																																																				replace = pamatch[1][pk]
																																																				replace = strings.ReplaceAll(replace, "#!#OP#!#", "(")
																																																				replace = strings.ReplaceAll(replace, "#!#CP#!#", ")")
																																																				newpmid = "[(" + strings.ReplaceAll(replace, Chr(0) + Chr(32), ") " + fmt.Sprintf("%f", spacew) + " (") + ")]"
																																																				pos = strings.Index(pmid, pmatch)
																																																				if pos != FALSE {
																																																																pmid = substr_replace(pmid, newpmid, pos, len(pmatch))
																																																				}
																																																				pos++
																																																			}
																																																			pamatch = nil
																																									}
																																									if t.inxobj {
																																																			// we are inside an XObject template
																																																			t.xobjects[t.xobjid]["outdata"] = pstart + "\n" + pmid + "\n" + pend
																																									} else {
																																																			t.setPageBuffer(startlinepage, pstart + "\n" + pmid + "\n" + pend)
																																									}
																																									endlinepos = len(pstart + "\n" + pmid + "\n")
																																} else {
																																									// non-unicode (single-byte characters)
																																									if t.font_stretching != 100 {
																																																			// word spacing (Tw) is affected by stretching
																																																			spacewidth /= t.font_stretching / 100
																																									}
																																									rs = fmt.Sprintf("%f Tw", spacewidth)
																																									pmid = preg_replace("/\[\(/x", rs + " [(", pmid)
																																									if t.inxobj {
																																																			// we are inside an XObject template
																																																			t.xobjects[t.xobjid]["outdata"] = pstart + "\n" + pmid + "\nBT 0 Tw ET\n" + pend
																																									} else {
																																																			t.setPageBuffer(startlinepage, pstart + "\n" + pmid + "\nBT 0 Tw ET\n" + pend)
																																									}
																																									endlinepos = len(pstart + "\n" + pmid + "\nBT 0 Tw ET\n")
																																}
																								}
																	}
																	// end of J
											}
											// end if $startlinex
											if t_x != 0 || yshift < 0 {
																	// shift the line
																	trx = fmt.Sprintf("1 0 0 1 %f %f cm", t_x * t.k, yshift * t.k)
																	pstart += "\nq\n" + trx + "\n" + pmid + "\nQ\n"
																	endlinepos = len(pstart)
																	if t.inxobj {
																								// we are inside an XObject template
																								t.xobjects[t.xobjid]["outdata"] = pstart + pend
																								for pak, pac := range t.xobjects[t.xobjid]["annotations"] {
																									if pak >= pask {
																																		t.xobjects[t.xobjid]["annotations"][pak]["x"] += t_x
																																		t.xobjects[t.xobjid]["annotations"][pak]["y"] -= yshift
																									}
																								}
																	} else {
																								t.setPageBuffer(startlinepage, pstart + pend)
																								// shift the annotations and links
																								if t.pageAnnots[t.page] != nil {
																																for pak, pac := range t.pageAnnots[t.page] {
																																	if pak >= pask {
																																											t.pageAnnots[t.page][pak]["x"] += t_x
																																											t.pageAnnots[t.page][pak]["y"] -= yshift
																																	}
																																}
																								}
																	}
																	t.y -= yshift
											}
						}
						pbrk = t.checkPageBreak(t.lasth)
						t.newline = false
						startlinex = t.x
						startliney = t.y
						if dom[dom[key]["parent"]]["value"] == "sup" {
											startliney -= 0.3 * t.fontSizePt / t.k
						} else if dom[dom[key]["parent"]]["value"] == "sub" {
											startliney -= t.fontSizePt / 0.7 / t.k
						} else {
											minstartliney = startliney
											maxbottomliney = t.y + t.GetCellHeight(fontsize / t.k)
						}
						startlinepage = t.page
						if endlinepos != nil && !pbrk {
											startlinepos = endlinepos
						} else {
											if t.inxobj {
																	// we are inside an XObject template
																	startlinepos = len(t.xobjects[t.xobjid]["outdata"])
											} else if !t.inFooter {
																	if t.footerlen[t.page] != nil {
																								t.footerpos[t.page] = t.pagelen[t.page] - t.footerlen[t.page]
																	} else {
																								t.footerpos[t.page] = t.pagelen[t.page]
																	}
																	startlinepos = t.footerpos[t.page]
											} else {
																	startlinepos = t.pagelen[t.page]
											}
						}
						endlinepos = nil
						plalign = lalign
						if t.pageAnnots[t.page] != nil {
											pask = len(t.pageAnnots[t.page])
						} else {
											pask = 0
						}
						if !dom[key]["tag"] && !dom[key]["opening"] && dom[key]["value"] == "table" && t.emptypagemrk[t.page] != nil && t.emptypagemrk[t.page] == t.pagelen[t.page] {
											t.SetFont(fontname, fontstyle, fontsize)
											if wfill {
																	t.SetFillColorArray(t.bgcolor)
											}
						}
		}

		// end newline

		if opentagpos != nil {
						opentagpos = nil
		}

		if dom[key]["tag"] {
						if dom[key]["opening"] {
											// get text indentation (if any)
											if dom[key]["text-indent"] != nil && dom[key]["block"] {
																	t.textindent = dom[key]["text-indent"]
																	t.newline = true
											}
											// table
											if dom[key]["value"] == "table" && dom[key]["cols"] != nil && dom[key]["cols"] > 0 {
																	// available page width
																	if t.rtl {
																								wtmp = t.x - t.lMargin
																	} else {
																								wtmp = t.w - t.rMargin - t.x
																	}
																	// get cell spacing
																	if dom[key]["attribute"]["cellspacing"] != nil {
																								clsp = t.GetHTMLUnitToUnits(dom[key]["attribute"]["cellspacing"], 1, "px")
																								cellspacing = map[string]interface{}{
																									"H": clsp,
																									"V": clsp,
																								}
																	} else if dom[key]["border-spacing"] != nil {
																								cellspacing = dom[key]["border-spacing"]
																	} else {
																								cellspacing = map[string]float64{
																									"H": 0,
																									"V": 0,
																								}
																	}
																	// table width
																	if dom[key]["width"] != nil {
																								table_width = t.GetHTMLUnitToUnits(dom[key]["width"], wtmp, "px")
																	} else {
																								table_width = wtmp
																	}
																	table_width -= 2 * cellspacing["H"]
																	if !t.inthead {
																								t.y += cellspacing["V"]
																	}
																	if t.rtl {
																								cellspacingx = -cellspacing["H"]
																	} else {
																								cellspacingx = cellspacing["H"]
																	}
																	// total table width without cellspaces
																	table_columns_width = table_width - cellspacing["H"] * dom[key]["cols"] - 1
																	// minimum column width
																	table_min_column_width = table_columns_width / dom[key]["cols"]
																	// array of custom column widths
																	table_colwidths = array_fill(0, dom[key]["cols"], table_min_column_width)
											}
											// table row
											if dom[key]["value"] == "tr" {
																	// reset column counter
																	colid = 0
											}
											// table cell
											if dom[key]["value"] == "td" || dom[key]["value"] == "th" {
																	trid = dom[key]["parent"]
																	table_el = dom[trid]["parent"]
																	if !dom[table_el]["cols"] != nil {
																								dom[table_el]["cols"] = dom[trid]["cols"]
																	}
																	// store border info
																	tdborder = 0
																	if dom[key]["border"] != nil && !Empty(dom[key]["border"]) {
																								tdborder = dom[key]["border"]
																	}
																	colspan = IntVal(dom[key]["attribute"]["colspan"])
																	if colspan <= 0 {
																								colspan = 1
																	}
																	old_cell_padding = t.cell_padding
																	if dom[dom[trid]["parent"]]["attribute"]["cellpadding"] != nil {
																								crclpd = t.GetHTMLUnitToUnits(dom[dom[trid]["parent"]]["attribute"]["cellpadding"], 1, "px")
																								current_cell_padding = map[string]interface{}{
																									"L": crclpd,
																									"T": crclpd,
																									"R": crclpd,
																									"B": crclpd,
																								}
																	} else if dom[dom[trid]["parent"]]["padding"] != nil {
																								current_cell_padding = dom[dom[trid]["parent"]]["padding"]
																	} else {
																								current_cell_padding = map[string]float64{
																									"L": 0,
																									"T": 0,
																									"R": 0,
																									"B": 0,
																								}
																	}
																	t.cell_padding = current_cell_padding
																	if dom[key]["height"] != nil {
																								// minimum cell height
																								cellh = t.GetHTMLUnitToUnits(dom[key]["height"], 0, "px")
																	} else {
																								cellh = 0
																	}
																	if dom[key]["content"] != nil {
																								cell_content = dom[key]["content"]
																	} else {
																								cell_content = "&nbsp;"
																	}
																	tagtype = dom[key]["value"]
																	parentid = key
																	for key < maxel && !dom[key]["tag"] && !dom[key]["opening"] && dom[key]["value"] == tagtype && dom[key]["parent"] == parentid {
																		// move $key index forward
																		key++
																	}
																	if !dom[trid]["startpage"] != nil {
																								dom[trid]["startpage"] = t.page
																	} else {
																								t.SetPage(dom[trid]["startpage"])
																	}
																	if !dom[trid]["startcolumn"] != nil {
																								dom[trid]["startcolumn"] = t.current_column
																	} else if t.current_column != dom[trid]["startcolumn"] {
																								tmpx = t.x
																								t.SelectColumn(dom[trid]["startcolumn"])
																								t.x = tmpx
																	}
																	if !dom[trid]["starty"] != nil {
																								dom[trid]["starty"] = t.y
																	} else {
																								t.y = dom[trid]["starty"]
																	}
																	if !dom[trid]["startx"] != nil {
																								dom[trid]["startx"] = t.x
																								t.x += cellspacingx
																	} else {
																								t.x += cellspacingx / 2
																	}
																	if dom[parentid]["attribute"]["rowspan"] != nil {
																								rowspan = IntVal(dom[parentid]["attribute"]["rowspan"])
																	} else {
																								rowspan = 1
																	}
																	// skip row-spanned cells started on the previous rows
																	if dom[table_el]["rowspans"] != nil {
																								rsk = 0
																								rskmax = len(dom[table_el]["rowspans"])
																								for rsk < rskmax {
																									trwsp = dom[table_el]["rowspans"][rsk]
																									rsstartx = trwsp["startx"]
																									rsendx = trwsp["endx"]
																									// account for margin changes
																									if trwsp["startpage"] < t.page {
																																		if t.rtl && t.pagedim[t.page]["orm"] != t.pagedim[trwsp["startpage"]]["orm"] {
																																												dl = t.pagedim[t.page]["orm"] - t.pagedim[trwsp["startpage"]]["orm"]
																																												rsstartx -= dl
																																												rsendx -= dl
																																		} else if !t.rtl && t.pagedim[t.page]["olm"] != t.pagedim[trwsp["startpage"]]["olm"] {
																																												dl = t.pagedim[t.page]["olm"] - t.pagedim[trwsp["startpage"]]["olm"]
																																												rsstartx += dl
																																												rsendx += dl
																																		}
																									}
																									if trwsp["rowspan"] > 0 && rsstartx > t.x - cellspacing["H"] - current_cell_padding["L"] - t.feps && rsstartx < t.x + cellspacing["H"] + current_cell_padding["R"] + t.feps && trwsp["starty"] < t.y - t.feps || trwsp["startpage"] < t.page || trwsp["startcolumn"] < t.current_column {
																																		// set the starting X position of the current cell
																																		t.x = rsendx + cellspacingx
																																		// increment column indicator
																																		colid += trwsp["colspan"]
																																		if trwsp["rowspan"] == 1 && dom[trid]["endy"] != nil && dom[trid]["endpage"] != nil && dom[trid]["endcolumn"] != nil && trwsp["endpage"] == dom[trid]["endpage"] && trwsp["endcolumn"] == dom[trid]["endcolumn"] {
																																												// set ending Y position for row
																																												dom[table_el]["rowspans"][rsk]["endy"] = max(dom[trid]["endy"], trwsp["endy"])
																																												dom[trid]["endy"] = dom[table_el]["rowspans"][rsk]["endy"]
																																		}
																																		rsk = 0
																									} else {
																																		rsk++
																									}
																								}
																	}
																	if dom[parentid]["width"] != nil {
																								// user specified width
																								cellw = t.GetHTMLUnitToUnits(dom[parentid]["width"], table_columns_width, "px")
																								tmpcw = cellw / colspan
																								for i = 0;i < colspan;i++ {
																									table_colwidths[colid + i] = tmpcw
																								}
																	} else {
																								// inherit column width
																								cellw = 0
																								for i = 0;i < colspan;i++ {
																									cellw += ternary(table_colwidths[colid + i] != nil,table_colwidths[colid + i],0)
																								}
																	}
																	cellw += colspan - 1 * cellspacing["H"]
																	// increment column indicator
																	colid += colspan
																	// add rowspan information to table element
																	if rowspan > 1 {
																								trsid = dom[table_el]["rowspans"] = append(dom[table_el]["rowspans"], map[string]float64{
																									"trid": trid,
																									"rowspan": rowspan,
																									"mrowspan": rowspan,
																									"colspan": colspan,
																									"startpage": t.page,
																									"startcolumn": t.current_column,
																									"startx": t.x,
																									"starty": t.y,
																								})
																	}
																	cellid = dom[trid]["cellpos"] = append(dom[trid]["cellpos"], map[string]float64{
																		"startx": t.x,
																	})
																	if rowspan > 1 {
																								dom[trid]["cellpos"][cellid - 1]["rowspanid"] = trsid - 1
																	}
																	// push background colors
																	if dom[parentid]["bgcolor"] != nil && dom[parentid]["bgcolor"] != false {
																								dom[trid]["cellpos"][cellid - 1]["bgcolor"] = dom[parentid]["bgcolor"]
																	}
																	// store border info
																	if !Empty(tdborder) {
																								dom[trid]["cellpos"][cellid - 1]["border"] = tdborder
																	}
																	prevLastH = t.lasth
																	// store some info for multicolumn mode
																	if t.rtl {
																								t.colxshift["x"] = t.w - t.x - t.rMargin
																	} else {
																								t.colxshift["x"] = t.x - t.lMargin
																	}
																	t.colxshift["s"] = cellspacing
																	t.colxshift["p"] = current_cell_padding
																	// ****** write the cell content ******
																	t.MultiCell(cellw, cellh, cell_content, false, lalign, false, 2, "", "", true, 0, true, true, 0, "T", false)
																	// restore some values
																	t.colxshift = map[string]interface{}{
																		"x": 0,
																		"s": map[string]float64{
																			"H": 0,
																			"V": 0,
																		},
																		"p": map[string]float64{
																			"L": 0,
																			"T": 0,
																			"R": 0,
																			"B": 0,
																		},
																	}
																	t.lasth = prevLastH
																	t.cell_padding = old_cell_padding
																	dom[trid]["cellpos"][cellid - 1]["endx"] = t.x
																	// update the end of row position
																	if rowspan <= 1 {
																								if dom[trid]["endy"] != nil {
																																if t.page == dom[trid]["endpage"] && t.current_column == dom[trid]["endcolumn"] {
																																									dom[trid]["endy"] = max(t.y, dom[trid]["endy"])
																																} else if t.page > dom[trid]["endpage"] || t.current_column > dom[trid]["endcolumn"] {
																																									dom[trid]["endy"] = t.y
																																}
																								} else {
																																dom[trid]["endy"] = t.y
																								}
																								if dom[trid]["endpage"] != nil {
																																dom[trid]["endpage"] = max(t.page, dom[trid]["endpage"])
																								} else {
																																dom[trid]["endpage"] = t.page
																								}
																								if dom[trid]["endcolumn"] != nil {
																																dom[trid]["endcolumn"] = max(t.current_column, dom[trid]["endcolumn"])
																								} else {
																																dom[trid]["endcolumn"] = t.current_column
																								}
																	} else {
																								// account for row-spanned cells
																								dom[table_el]["rowspans"][trsid - 1]["endx"] = t.x
																								dom[table_el]["rowspans"][trsid - 1]["endy"] = t.y
																								dom[table_el]["rowspans"][trsid - 1]["endpage"] = t.page
																								dom[table_el]["rowspans"][trsid - 1]["endcolumn"] = t.current_column
																	}
																	if dom[table_el]["rowspans"] != nil {
																								// update endy and endpage on rowspanned cells
																								for k, trwsp := range dom[table_el]["rowspans"] {
																									if trwsp["rowspan"] > 0 {
																																		if dom[trid]["endpage"] != nil {
																																												if trwsp["endpage"] == dom[trid]["endpage"] && trwsp["endcolumn"] == dom[trid]["endcolumn"] {
																																																							dom[table_el]["rowspans"][k]["endy"] = max(dom[trid]["endy"], trwsp["endy"])
																																												} else if trwsp["endpage"] < dom[trid]["endpage"] || trwsp["endcolumn"] < dom[trid]["endcolumn"] {
																																																							dom[table_el]["rowspans"][k]["endy"] = dom[trid]["endy"]
																																																							dom[table_el]["rowspans"][k]["endpage"] = dom[trid]["endpage"]
																																																							dom[table_el]["rowspans"][k]["endcolumn"] = dom[trid]["endcolumn"]
																																												} else {
																																																							dom[trid]["endy"] = t.pagedim[dom[trid]["endpage"]]["hk"] - t.pagedim[dom[trid]["endpage"]]["bm"]
																																												}
																																		}
																									}
																								}
																	}
																	t.x += cellspacingx / 2
											} else {
																	// opening tag (or self-closing tag)
																	if !opentagpos != nil {
																								if t.inxobj {
																																// we are inside an XObject template
																																opentagpos = len(t.xobjects[t.xobjid]["outdata"])
																								} else if !t.inFooter {
																																if t.footerlen[t.page] != nil {
																																									t.footerpos[t.page] = t.pagelen[t.page] - t.footerlen[t.page]
																																} else {
																																									t.footerpos[t.page] = t.pagelen[t.page]
																																}
																																opentagpos = t.footerpos[t.page]
																								}
																	}
																	dom = t.openHTMLTagHandler(dom, key, cell)
											}
						} else {
											// closing tag
											prev_numpages = t.numpages
											old_bordermrk = t.bordermrk[t.page]
											dom = t.closeHTMLTagHandler(dom, key, cell, maxbottomliney)
											if t.bordermrk[t.page] > old_bordermrk {
																	startlinepos += t.bordermrk[t.page] - old_bordermrk
											}
											if prev_numpages > t.numpages {
																	startlinepage = t.page
											}
						}
		} else if len(dom[key]["value"]) > 0 {
						// print list-item
						if !empty_string(t.lispacer) && t.lispacer != "^" {
											t.SetFont(pfontname, pfontstyle, pfontsize)
											t.ResetLastH()
											minstartliney = t.y
											maxbottomliney = startliney + t.GetCellHeight(t.fontSize)
											if is_numeric(pfontsize) && pfontsize > 0 {
																	t.putHtmlListBullet(t.listnum, t.lispacer, pfontsize)
											}
											t.SetFont(curfontname, curfontstyle, curfontsize)
											t.ResetLastH()
											if is_numeric(pfontsize) && pfontsize > 0 && is_numeric(curfontsize) && curfontsize > 0 && pfontsize != curfontsize {
																	pfontascent = t.GetFontAscent(pfontname, pfontstyle, pfontsize)
																	pfontdescent = t.GetFontDescent(pfontname, pfontstyle, pfontsize)
																	t.y += t.GetCellHeight(pfontsize - curfontsize / t.k) + pfontascent - curfontascent - pfontdescent + curfontdescent / 2
																	minstartliney = min(t.y, minstartliney)
																	maxbottomliney = max(t.y + t.GetCellHeight(pfontsize / t.k), maxbottomliney)
											}
						}
						// text
						t.htmlvspace = 0
						isRTLString = PregMatch(&ParamsPregMatch{Pattern: uni_RE_PATTERN_RTL, Input: dom[key]["value"]}) == 1 || PregMatch(&ParamsPregMatch{Pattern: uni_RE_PATTERN_ARABIC, Input: dom[key]["value"]})
						if !t.premode && t.IsRTLTextDir() && !isRTLString {
											// reverse spaces order
											lsp = ""
											// left spaces
											rsp = ""
											// right spaces
											if PregMatch(&ParamsPregMatch{Pattern: "/^(" + t.re_space["p"] + "+)/" + t.re_space["m"], Input: dom[key]["value"], Matches: &matches})== 1 {
																	lsp = matches[1]
											}
											if PregMatch(&ParamsPregMatch{Pattern: "/(" + t.re_space["p"] + "+)$/" + t.re_space["m"], Input: dom[key]["value"], Matches: &matches})== 1 {
																	rsp = matches[1]
											}
											dom[key]["value"] = rsp + t.StringTrim(dom[key]["value"]) + lsp
						}
						if newline {
											if !t.premode {
																	prelen = len(dom[key]["value"])
																	if t.IsRTLTextDir() && !isRTLString {
																								// right trim except non-breaking space
																								dom[key]["value"] = t.StringRightTrim(dom[key]["value"])
																	} else {
																								// left trim except non-breaking space
																								dom[key]["value"] = t.StringLeftTrim(dom[key]["value"])
																	}
																	postlen = len(dom[key]["value"])
																	if postlen == 0 && prelen > 0 {
																								dom[key]["trimmed_space"] = true
																	}
											}
											newline = false
											firstblock = true
						} else {
											firstblock = false
											// replace empty multiple spaces string with a single space
											dom[key]["value"] = preg_replace("/^" + t.re_space["p"] + "+$/" + t.re_space["m"], Chr(32), dom[key]["value"])
						}
						strrest = ""
						if t.rtl {
											t.x -= t.textindent
						} else {
											t.x += t.textindent
						}
						if !dom[key]["trimmed_space"] != nil || !dom[key]["trimmed_space"] {
											strlinelen = t.GetStringWidth(dom[key]["value"])
											if !Empty(t.hREF) && t.hREF["url"] != nil {
																	// HTML <a> Link
																	hrefcolor = ""
																	if dom[dom[key]["parent"]]["fgcolor"] != nil && dom[dom[key]["parent"]]["fgcolor"] != false {
																								hrefcolor = dom[dom[key]["parent"]]["fgcolor"]
																	}
																	hrefstyle = -1
																	if dom[dom[key]["parent"]]["fontstyle"] != nil && dom[dom[key]["parent"]]["fontstyle"] != false {
																								hrefstyle = dom[dom[key]["parent"]]["fontstyle"]
																	}
																	strrest = t.AddHtmlLink(t.hREF["url"], dom[key]["value"], wfill, true, hrefcolor, hrefstyle, true)
											} else {
																	wadj = 0
																	// space to leave for block continuity
																	if t.rtl {
																								cwa = t.x - t.lMargin
																	} else {
																								cwa = t.w - t.rMargin - t.x
																	}
																	if strlinelen < cwa && dom[key + 1] != nil && dom[key + 1]["tag"] && !dom[key + 1]["block"] {
																								// check the next text blocks for continuity
																								nkey = key + 1
																								write_block = true
																								same_textdir = true
																								tmp_fontname = t.fontFamily
																								tmp_fontstyle = t.fontStyle
																								tmp_fontsize = t.fontSizePt
																								for write_block && dom[nkey] != nil {
																									if dom[nkey]["tag"] {
																																		if dom[nkey]["block"] {
																																												// end of block
																																												write_block = false
																																		}
																																		tmp_fontname = ternary(dom[nkey]["fontname"] != nil,dom[nkey]["fontname"],t.fontFamily)
																																		tmp_fontstyle = ternary(dom[nkey]["fontstyle"] != nil,dom[nkey]["fontstyle"],t.fontStyle)
																																		tmp_fontsize = ternary(dom[nkey]["fontsize"] != nil,dom[nkey]["fontsize"],t.fontSizePt)
																																		same_textdir = dom[nkey]["dir"] == dom[key]["dir"]
																									} else {
																																		nextstr = pregSplit("/" + t.re_space["p"] + "+/", t.re_space["m"], dom[nkey]["value"])
																																		if nextstr[0] != nil && same_textdir {
																																												wadj += t.GetStringWidth(nextstr[0], tmp_fontname, tmp_fontstyle, tmp_fontsize)
																																												if nextstr[1] != nil {
																																																							write_block = false
																																												}
																																		}
																									}
																									nkey++
																								}
																	}
																	if wadj > 0 && strlinelen + wadj >= cwa {
																								wadj = 0
																								nextstr = pregSplit("/" + t.re_space["p"] + "/", t.re_space["m"], dom[key]["value"])
																								numblks = len(nextstr)
																								if numblks > 1 {
																																// try to split on blank spaces
																																wadj = cwa - strlinelen + t.GetStringWidth(nextstr[numblks - 1])
																								} else {
																																// set the entire block on new line
																																wadj = t.GetStringWidth(nextstr[0])
																								}
																	}
																	// check for reversed text direction
																	if wadj > 0 && t.rtl && t.tmprtl == "L" || !t.rtl && t.tmprtl == "R" {
																								// LTR text on RTL direction or RTL text on LTR direction
																								reverse_dir = true
																								t.rtl = !t.rtl
																								revshift = strlinelen + wadj + 0.000001
																								// add little quantity for rounding problems
																								if t.rtl {
																																t.x += revshift
																								} else {
																																t.x -= revshift
																								}
																								xws = t.x
																	}
																	// ****** write only until the end of the line and get the rest ******
																	strrest = t.Write(t.lasth, dom[key]["value"], "", wfill, "", false, 0, true, firstblock, 0, wadj)
																	// restore default direction
																	if reverse_dir && wadj == 0 {
																								t.x = xws
																								// @phpstan-ignore-line
																								t.rtl = !t.rtl
																								reverse_dir = false
																	}
											}
						}
						t.textindent = 0
						if len(strrest) > 0 {
											// store the remaining string on the previous $key position
											t.newline = true
											if strrest == dom[key]["value"] {
																	// used to avoid infinite loop
																	loop++
											} else {
																	loop = 0
											}
											dom[key]["value"] = strrest
											if cell {
																	if t.rtl {
																								t.x -= t.cell_padding["R"]
																	} else {
																								t.x += t.cell_padding["L"]
																	}
											}
											if loop < 3 {
																	key--
											}
						} else {
											loop = 0
											// add the positive font spacing of the last character (if any)
											if t.font_spacing > 0 {
																	if t.rtl {
																								t.x -= t.font_spacing
																	} else {
																								t.x += t.font_spacing
																	}
											}
						}
		}

		key++
		if dom[key]["tag"] != nil && dom[key]["tag"] && !dom[key]["opening"] != nil || !dom[key]["opening"] && dom[dom[key]["parent"]]["attribute"]["nobr"] != nil && dom[dom[key]["parent"]]["attribute"]["nobr"] == "true" {
						// check if we are on a new page or on a new column
						if !undo && t.y < t.start_transaction_y || dom[key]["value"] == "tr" && dom[dom[key]["parent"]]["endy"] < t.start_transaction_y {
											// we are on a new page or on a new column and the total object height is less than the available vertical space.
											// restore previous object
											t.RollbackTransaction(true)
											// restore previous values
											for vkey, vval := range this_method_vars {
												vkey = vval
											}
											if !Empty(dom[key]["thead"]) {
																	t.inthead = true
											}
											// add a page (or trig AcceptPageBreak() for multicolumn mode)
											pre_y = t.y
											if !t.checkPageBreak(t.pageBreakTrigger + 1) && t.y < pre_y {
																	startliney = t.y
											}
											undo = true
											// avoid infinite loop
						} else {
											undo = false
						}
		}

	}

	// end for each $key

	// align the last line

	if startlinex != nil {
				yshift = minstartliney - startliney
				if yshift > 0 || t.page > startlinepage {
								yshift = 0
				}
				t_x = 0
				// the last line must be shifted to be aligned as requested
				linew = abs(t.endlinex - startlinex)
				if t.inxobj {
								// we are inside an XObject template
								pstart = Substr(&ParamsSubstr{s: t.xobjects[t.xobjid]["outdata"], start: 0, length: startlinepos})
								if opentagpos != nil {
													midpos = opentagpos
								} else {
													midpos = 0
								}
								if midpos > 0 {
													pmid = Substr(&ParamsSubstr{s: t.xobjects[t.xobjid]["outdata"], start: startlinepos, length: midpos - startlinepos})
													pend = Substr(&ParamsSubstr{s: t.xobjects[t.xobjid]["outdata"], start: midpos})
								} else {
													pmid = Substr(&ParamsSubstr{s: t.xobjects[t.xobjid]["outdata"], start: startlinepos})
													pend = ""
								}
				} else {
								pstart = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: 0, length: startlinepos})
								if opentagpos != nil && t.footerlen[startlinepage] != nil && !t.inFooter {
													t.footerpos[startlinepage] = t.pagelen[startlinepage] - t.footerlen[startlinepage]
													midpos = min(opentagpos, t.footerpos[startlinepage])
								} else if opentagpos != nil {
													midpos = opentagpos
								} else if t.footerlen[startlinepage] != nil && !t.inFooter {
													t.footerpos[startlinepage] = t.pagelen[startlinepage] - t.footerlen[startlinepage]
													midpos = t.footerpos[startlinepage]
								} else {
													midpos = 0
								}
								if midpos > 0 {
													pmid = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: startlinepos, length: midpos - startlinepos})
													pend = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: midpos})
								} else {
													pmid = Substr(&ParamsSubstr{s: t.getPageBuffer(startlinepage), start: startlinepos})
													pend = ""
								}
				}
				if plalign == "C" || plalign == "R" && !t.rtl || plalign == "L" && t.rtl {
								// calculate shifting amount
								tw = w
								if t.lMargin != prevlMargin {
													tw += prevlMargin - t.lMargin
								}
								if t.rMargin != prevrMargin {
													tw += prevrMargin - t.rMargin
								}
								one_space_width = t.GetStringWidth(Chr(32))
								no = 0
								// number of spaces on a line contained on a single block
								if t.IsRTLTextDir() {
													// RTL
													// remove left space if exist
													pos1 = revstrpos(pmid, "[(")
													if pos1 > 0 {
																			pos1 = IntVal(pos1)
																			if t.IsUnicodeFont() {
																										pos2 = IntVal(revstrpos(pmid, "[(" + Chr(0) + Chr(32)))
																										spacelen = 2
																			} else {
																										pos2 = IntVal(revstrpos(pmid, "[(" + Chr(32)))
																										spacelen = 1
																			}
																			if pos1 == pos2 {
																										pmid = Substr(&ParamsSubstr{s: pmid, start: 0, length: pos1 + 2}) + Substr(&ParamsSubstr{s: pmid, start: pos1 + 2 + spacelen})
																										if Substr(&ParamsSubstr{s: pmid, start: pos1, length: 4}) == "[()]" {
																																		linew -= one_space_width
																										} else if pos1 == strings.Index(pmid, "[(") {
																																		no = 1
																										}
																			}
													}
								} else {
													// LTR
													// remove right space if exist
													pos1 = revstrpos(pmid, ")]")
													if pos1 > 0 {
																			pos1 = IntVal(pos1)
																			if t.IsUnicodeFont() {
																										pos2 = IntVal(revstrpos(pmid, Chr(0) + Chr(32) + ")]")) + 2
																										spacelen = 2
																			} else {
																										pos2 = IntVal(revstrpos(pmid, Chr(32) + ")]")) + 1
																										spacelen = 1
																			}
																			if pos1 == pos2 {
																										pmid = Substr(&ParamsSubstr{s: pmid, start: 0, length: pos1 - spacelen}) + Substr(&ParamsSubstr{s: pmid, start: pos1})
																										linew -= one_space_width
																			}
													}
								}
								mdiff = tw - linew
								if plalign == "C" {
													if t.rtl {
																			t_x = -mdiff / 2
													} else {
																			t_x = mdiff / 2
													}
								} else if plalign == "R" {
													// right alignment on LTR document
													t_x = mdiff
								} else if plalign == "L" {
													// left alignment on RTL document
													t_x = -mdiff
								}
				}
				// end if startlinex
				if t_x != 0 || yshift < 0 {
								// shift the line
								trx = fmt.Sprintf("1 0 0 1 %f %f cm", t_x * t.k, yshift * t.k)
								pstart += "\nq\n" + trx + "\n" + pmid + "\nQ\n"
								endlinepos = len(pstart)
								if t.inxobj {
													// we are inside an XObject template
													t.xobjects[t.xobjid]["outdata"] = pstart + pend
													for pak, pac := range t.xobjects[t.xobjid]["annotations"] {
														if pak >= pask {
																					t.xobjects[t.xobjid]["annotations"][pak]["x"] += t_x
																					t.xobjects[t.xobjid]["annotations"][pak]["y"] -= yshift
														}
													}
								} else {
													t.setPageBuffer(startlinepage, pstart + pend)
													// shift the annotations and links
													if t.pageAnnots[t.page] != nil {
																			for pak, pac := range t.pageAnnots[t.page] {
																				if pak >= pask {
																												t.pageAnnots[t.page][pak]["x"] += t_x
																												t.pageAnnots[t.page][pak]["y"] -= yshift
																				}
																			}
													}
								}
								t.y -= yshift
								yshift = 0
				}
	}

	// restore previous values

	t.setGraphicVars(gvars)
	if t.num_columns > 1 {
				t.SelectColumn()
	} else if t.page > prevPage {
				t.lMargin = t.pagedim[t.page]["olm"]
				t.rMargin = t.pagedim[t.page]["orm"]
	}

	// restore previous list state

	t.cell_height_ratio = prev_cell_height_ratio
	t.listnum = prev_listnum
	t.listordered = prev_listordered
	t.listcount = prev_listcount
	t.lispacer = prev_lispacer
	if ln && !cell && dom[key - 1]["value"] == "table" {
				t.Ln(t.lasth)
				if t.y < maxbottomliney && startlinepage == t.page {
								t.y = maxbottomliney
				}
	}

	dom = nil
}

func (t *TCPDF) openHTMLTagHandler(dom interface{}, key float64, cell bool) interface{} {
		var values 
	var cn 
	var hbc float64
	var name string
	var lnky float64
	var _type interface{}
	var hbz float64
	var checked bool
	var hrHeight interface{}
	var cur_h 
	var hb float64
	var opts interface{}
	var testscrtype interface{}
	var pre_h 
	var img string
	var value string
	var tcpdf_tag_data interface{}
	var page float64
	var hrWidth float64
	var on 
	var pba interface{}
	var reg *[]interface{}
	var _SERVER string
	var w float64
	var lnkdata interface{}
	var findroot interface{}
	var pad interface{}
	var options interface{}
	tag := dom[key]
	parent := dom[dom[key]["parent"]]
	firsttag := key == 1
	// check for text direction attribute

	if tag["dir"] != nil {
				t.SetTempRTL(tag["dir"])
	} else {
				t.tmprtl = false
	}

	if tag["block"] {
				hbz = 0
				// distance from y to line bottom
				hb = 0
				// vertical space between block tags
				// calculate vertical space for block tags
				if t.tagvspaces[tag["value"]][0]["h"] != nil && !Empty(t.tagvspaces[tag["value"]][0]["h"]) && t.tagvspaces[tag["value"]][0]["h"] >= 0 {
								cur_h = t.tagvspaces[tag["value"]][0]["h"]
				} else if tag["fontsize"] != nil {
								cur_h = t.GetCellHeight(tag["fontsize"] / t.k)
				} else {
								cur_h = t.GetCellHeight(t.fontSize)
				}
				if t.tagvspaces[tag["value"]][0]["n"] != nil {
								on = t.tagvspaces[tag["value"]][0]["n"]
				} else if PregMatch(&ParamsPregMatch{Pattern: `[h][0-9]`, Input: tag["value"]}) > 0 {
								on = 0.6
				} else {
								on = 1
				}
				if !t.tagvspaces[tag["value"]] != nil && slices.Contains([]string{
					"div",
					"dt",
					"dd",
					"li",
					"br",
					"hr",
				}, tag["value"]) {
								hb = 0
				} else {
								hb = on * cur_h
				}
				if t.htmlvspace <= 0 && on > 0 {
								if parent["fontsize"] != nil {
													hbz = parent["fontsize"] / t.k * t.cell_height_ratio
								} else {
													hbz = t.GetCellHeight(t.fontSize)
								}
				}
				if dom[key - 1] != nil && dom[key - 1]["value"] == "table" {
								// fix vertical space after table
								hbz = 0
				}
				// closing vertical space
				hbc = 0
				if t.tagvspaces[tag["value"]][1]["h"] != nil && !Empty(t.tagvspaces[tag["value"]][1]["h"]) && t.tagvspaces[tag["value"]][1]["h"] >= 0 {
								pre_h = t.tagvspaces[tag["value"]][1]["h"]
				} else if parent["fontsize"] != nil {
								pre_h = t.GetCellHeight(parent["fontsize"] / t.k)
				} else {
								pre_h = t.GetCellHeight(t.fontSize)
				}
				if t.tagvspaces[tag["value"]][1]["n"] != nil {
								cn = t.tagvspaces[tag["value"]][1]["n"]
				} else if PregMatch(&ParamsPregMatch{Pattern: `[h][0-9]`, Input: tag["value"]}) > 0 {
								cn = 0.6
				} else {
								cn = 1
				}
				if t.tagvspaces[tag["value"]][1] != nil {
								hbc = cn * pre_h
				}
	}

	// Opening tag

	switch tag["value"] {
	case "table":
		{
		cp := 0
		cs := 0
		dom[key]["rowspans"] = []interface{}{
		}
		if !dom[key]["attribute"]["nested"] != nil || dom[key]["attribute"]["nested"] != "true" {
						t.htmlvspace = 0
						// set table header
						if !empty_string(dom[key]["thead"]) {
											// set table header
											t.thead = dom[key]["thead"]
											if !t.theadMargins != nil || Empty(t.theadMargins) {
																	t.theadMargins = []interface{}{
																	}
																	t.theadMargins["cell_padding"] = t.cell_padding
																	t.theadMargins["lmargin"] = t.lMargin
																	t.theadMargins["rmargin"] = t.rMargin
																	t.theadMargins["page"] = t.page
																	t.theadMargins["cell"] = cell
																	t.theadMargins["gvars"] = t.getGraphicVars()
											}
						}
		}

		// store current margins and page

		dom[key]["old_cell_padding"] = t.cell_padding
		if tag["attribute"]["cellpadding"] != nil {
						pad = t.GetHTMLUnitToUnits(tag["attribute"]["cellpadding"], 1, "px")
						t.SetCellPadding(pad)
		} else if tag["padding"] != nil {
						t.cell_padding = tag["padding"]
		}

		if tag["attribute"]["cellspacing"] != nil {
						cs = t.GetHTMLUnitToUnits(tag["attribute"]["cellspacing"], 1, "px")
		} else if tag["border-spacing"] != nil {
						cs = tag["border-spacing"]["V"]
		}

		prev_y := t.y
		if t.checkPageBreak(2 * cp + 2 * cs + t.lasth, "", false) || t.y < prev_y {
						t.inthead = true
						// add a page (or trig AcceptPageBreak() for multicolumn mode)
						t.checkPageBreak(t.pageBreakTrigger + 1)
		}

		break
		}
	case "tr":
		{
		// array of columns positions

		dom[key]["cellpos"] = []interface{}{
		}
		break
		}
	case "hr":
		{
		if tag["height"] != nil && tag["height"] != "" {
						hrHeight = t.GetHTMLUnitToUnits(tag["height"], 1, "px")
		} else {
						hrHeight = t.GetLineWidth()
		}

		t.addHTMLVertSpace(hbz, max(hb, hrHeight / 2), cell, firsttag)
		x := t.GetX()
		y := t.GetY()
		wtmp := t.w - t.lMargin - t.rMargin
		if cell {
						wtmp -= t.cell_padding["L"] + t.cell_padding["R"]
		}

		if tag["width"] != nil && tag["width"] != "" {
						hrWidth = t.GetHTMLUnitToUnits(tag["width"], wtmp, "px")
		} else {
						hrWidth = wtmp
		}

		prevlinewidth := t.GetLineWidth()
		t.SetLineWidth(hrHeight)
		lineStyle := []interface{}{
		}
		if tag["fgcolor"] != nil {
						lineStyle["color"] = tag["fgcolor"]
		}

		if tag["fgcolor"] != nil {
						lineStyle["color"] = tag["fgcolor"]
		}

		if tag["style"]["cap"] != nil {
						lineStyle["cap"] = tag["style"]["cap"]
		}

		if tag["style"]["join"] != nil {
						lineStyle["join"] = tag["style"]["join"]
		}

		if tag["style"]["dash"] != nil {
						lineStyle["dash"] = tag["style"]["dash"]
		}

		if tag["style"]["phase"] != nil {
						lineStyle["phase"] = tag["style"]["phase"]
		}

		lineStyle = array_filter(lineStyle)
		t.Line(x, y, x + hrWidth, y, lineStyle)
		t.SetLineWidth(prevlinewidth)
		t.addHTMLVertSpace(max(hbc, hrHeight / 2), 0, cell, !dom[key + 1] != nil)
		break
		}
	case "a":
		{
		if array_key_exists("href", tag["attribute"]) {
						t.hREF["url"] = tag["attribute"]["href"]
		}

		break
		}
	case "img":
		{
		if Empty(tag["attribute"]["src"]) {
						break
		}

		imgsrc := tag["attribute"]["src"]
		if imgsrc[0] == "@" {
						// data stream
						imgsrc = "@" + base64_decode(Substr(&ParamsSubstr{s: imgsrc, start: 1}))
						_type = ternary(PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)<svg([^\>]*)>`, Input: imgsrc}),"svg","")
		} else if PregMatch(&ParamsPregMatch{Pattern: `^data:image/([^;]*);base64,(.*)`, Input: imgsrc, Matches: &reg}) {
						imgsrc = "@" + base64_decode(reg[2])
						_type = reg[1]
		} else if strings.Index(imgsrc, "../") != false {
						// accessing parent folders is not allowed
						break
		} else if t.allowLocalFiles && Substr(&ParamsSubstr{s: imgsrc, start: 0, length: 7}) == "file://" {
						// get image type from a local file path
						imgsrc = Substr(&ParamsSubstr{s: imgsrc, start: 7})
						_type = getImageFileType(imgsrc)
		} else {
						if imgsrc[0] == "/" && !Empty(_SERVER["DOCUMENT_ROOT"]) && _SERVER["DOCUMENT_ROOT"] != "/" {
											// fix image path
											findroot = strings.Index(imgsrc, _SERVER["DOCUMENT_ROOT"])
											if findroot == false || findroot > 1 {
																	if Substr(&ParamsSubstr{s: _SERVER["DOCUMENT_ROOT"], start: -1}) == "/" {
																								imgsrc = Substr(&ParamsSubstr{s: _SERVER["DOCUMENT_ROOT"], start: 0, length: -1}) + imgsrc
																	} else {
																								imgsrc = _SERVER["DOCUMENT_ROOT"] + imgsrc
																	}
											}
											imgsrc = urldecode(imgsrc)
											testscrtype = parse_url(imgsrc)
											if Empty(testscrtype["query"]) {
																	// convert URL to server path
																	imgsrc = strings.ReplaceAll(imgsrc, K_PATH_URL, K_PATH_MAIN)
											} else if PregMatch(&ParamsPregMatch{Pattern: `^https?://`, Input: imgsrc}) != 1 {
																	// convert URL to server path
																	imgsrc = strings.ReplaceAll(imgsrc, K_PATH_MAIN, K_PATH_URL)
											}
						}
						// get image type
						_type = getImageFileType(imgsrc)
		}

		if !tag["width"] != nil {
						tag["width"] = 0
		}

		if !tag["height"] != nil {
						tag["height"] = 0
		}

		// if (!isset($tag['attribute']['align'])) {

		// the only alignment supported is "bottom"

		// further development is required for other modes.

		tag["attribute"]["align"] = "bottom"
		// }

		switch tag["attribute"]["align"] {
		case "top":
			{
			align := "T"
			break
			}
		case "middle":
			{
			align = "M"
			break
			}
		case "bottom":
			{
			align = "B"
			break
			}
		default:
		}

		prevy := t.y
		xpos := t.x
		imglink := ""
		if t.hREF["url"] != nil && !empty_string(t.hREF["url"]) {
						imglink = t.hREF["url"]
						if imglink[0] == "#" {
											// convert url to internal link
											lnkdata = strings.Split(",", imglink)
											if lnkdata[0] != nil {
																	page = IntVal(Substr(&ParamsSubstr{s: lnkdata[0], start: 1}))
																	if Empty(page) || page <= 0 {
																								page = t.page
																	}
																	if lnkdata[1] != nil && len(lnkdata[1]) > 0 {
																								lnky = FloatVal(lnkdata[1])
																	} else {
																								lnky = 0
																	}
																	imglink = t.AddLink()
																	t.SetLink(imglink, lnky, page)
											}
						}
		}

		border := 0
		if tag["border"] != nil && !Empty(tag["border"]) {
						// currently only support 1 (frame) or a combination of 'LTRB'
						border = tag["border"]
		}

		iw := ""
		if tag["width"] != nil {
						iw = t.GetHTMLUnitToUnits(tag["width"], tag["fontsize"] / t.k, "px", false)
		}

		ih := ""
		if tag["height"] != nil {
						ih = t.GetHTMLUnitToUnits(tag["height"], tag["fontsize"] / t.k, "px", false)
		}

		if _type == "eps" || _type == "ai" {
						t.ImageEps(imgsrc, xpos, t.y, iw, ih, imglink, true, align, "", border, true)
		} else if _type == "svg" {
						t.ImageSVG(imgsrc, xpos, t.y, iw, ih, imglink, align, "", border, true)
		} else {
						t.Image(imgsrc, xpos, t.y, iw, ih, "", imglink, align, false, 300, "", false, false, border, false, false, true)
		}

		switch align {
		case "T":
			{
			t.y = prevy
			break
			}
		case "M":
			{
			t.y = t.img_rb_y + prevy - t.GetCellHeight(tag["fontsize"] / t.k) / 2
			break
			}
		case "B":
			{
			t.y = t.img_rb_y - t.GetCellHeight(tag["fontsize"] / t.k) - t.GetFontDescent(tag["fontname"], tag["fontstyle"], tag["fontsize"]) * t.cell_height_ratio
			break
			}
		}

		break
		}
	case "dl":
		{
		t.listnum++
		if t.listnum == 1 {
						t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		} else {
						t.addHTMLVertSpace(0, 0, cell, firsttag)
		}

		break
		}
	case "dt":
		{
		t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		break
		}
	case "dd":
		{
		if t.rtl {
						t.rMargin += t.listindent
		} else {
						t.lMargin += t.listindent
		}

		t.listindentlevel++
		t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		break
		}
	case "ul":
	case "ol":
		{
		t.listnum++
		if tag["value"] == "ol" {
						t.listordered[t.listnum] = true
		} else {
						t.listordered[t.listnum] = false
		}

		if tag["attribute"]["start"] != nil {
						t.listcount[t.listnum] = IntVal(tag["attribute"]["start"]) - 1
		} else {
						t.listcount[t.listnum] = 0
		}

		if t.rtl {
						t.rMargin += t.listindent
						t.x -= t.listindent
		} else {
						t.lMargin += t.listindent
						t.x += t.listindent
		}

		t.listindentlevel++
		if t.listnum == 1 {
						if key > 1 {
											t.addHTMLVertSpace(hbz, hb, cell, firsttag)
						}
		} else {
						t.addHTMLVertSpace(0, 0, cell, firsttag)
		}

		break
		}
	case "li":
		{
		if key > 2 {
						t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		}

		if t.listordered[t.listnum] {
						// ordered item
						if parent["attribute"]["type"] != nil && !empty_string(parent["attribute"]["type"]) {
											t.lispacer = parent["attribute"]["type"]
						} else if parent["listtype"] != nil && !empty_string(parent["listtype"]) {
											t.lispacer = parent["listtype"]
						} else if t.lisymbol != nil && !empty_string(t.lisymbol) {
											t.lispacer = t.lisymbol
						} else {
											t.lispacer = "#"
						}
						t.listcount[t.listnum]++
						if tag["attribute"]["value"] != nil {
											t.listcount[t.listnum] = IntVal(tag["attribute"]["value"])
						}
		} else {
						// unordered item
						if parent["attribute"]["type"] != nil && !empty_string(parent["attribute"]["type"]) {
											t.lispacer = parent["attribute"]["type"]
						} else if parent["listtype"] != nil && !empty_string(parent["listtype"]) {
											t.lispacer = parent["listtype"]
						} else if t.lisymbol != nil && !empty_string(t.lisymbol) {
											t.lispacer = t.lisymbol
						} else {
											t.lispacer = "!"
						}
		}

		break
		}
	case "blockquote":
		{
		if t.rtl {
						t.rMargin += t.listindent
		} else {
						t.lMargin += t.listindent
		}

		t.listindentlevel++
		t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		break
		}
	case "br":
		{
		t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		break
		}
	case "div":
		{
		t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		break
		}
	case "p":
		{
		t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		break
		}
	case "pre":
		{
		t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		t.premode = true
		break
		}
	case "sup":
		{
		t.SetXY(t.GetX(), t.GetY() - 0.7 * t.fontSizePt / t.k)
		break
		}
	case "sub":
		{
		t.SetXY(t.GetX(), t.GetY() + 0.3 * t.fontSizePt / t.k)
		break
		}
	case "h1":
	case "h2":
	case "h3":
	case "h4":
	case "h5":
	case "h6":
		{
		t.addHTMLVertSpace(hbz, hb, cell, firsttag)
		break
		}
	case "form":
		{
		if tag["attribute"]["action"] != nil {
						t.form_action = tag["attribute"]["action"]
		} else {
						t.Error("Please explicitly set action attribute path!")
		}

		if tag["attribute"]["enctype"] != nil {
						t.form_enctype = tag["attribute"]["enctype"]
		} else {
						t.form_enctype = "application/x-www-form-urlencoded"
		}

		if tag["attribute"]["method"] != nil {
						t.form_mode = tag["attribute"]["method"]
		} else {
						t.form_mode = "post"
		}

		break
		}
	case "input":
		{
		if tag["attribute"]["name"] != nil && !empty_string(tag["attribute"]["name"]) {
						name = tag["attribute"]["name"]
		} else {
						break
		}

		prop := []interface{}{
		}
		opt := []interface{}{
		}
		if tag["attribute"]["readonly"] != nil && !empty_string(tag["attribute"]["readonly"]) {
						prop["readonly"] = true
		}

		if tag["attribute"]["value"] != nil && !empty_string(tag["attribute"]["value"]) {
						value = tag["attribute"]["value"]
		}

		if tag["attribute"]["maxlength"] != nil && !empty_string(tag["attribute"]["maxlength"]) {
						opt["maxlen"] = IntVal(tag["attribute"]["maxlength"])
		}

		h := t.GetCellHeight(t.fontSize)
		if tag["attribute"]["size"] != nil && !empty_string(tag["attribute"]["size"]) {
						w = IntVal(tag["attribute"]["size"]) * t.GetStringWidth(Chr(32)) * 2
		} else {
						w = h
		}

		if tag["attribute"]["checked"] != nil && tag["attribute"]["checked"] == "checked" || tag["attribute"]["checked"] == "true" {
						checked = true
		} else {
						checked = false
		}

		if tag["align"] != nil {
						switch tag["align"] {
						case "C":
							{
							opt["q"] = 1
							break
							}
						case "R":
							{
							opt["q"] = 2
							break
							}
						case "L":
						default:
						}
		}

		switch tag["attribute"]["type"] {
		case "text":
			{
			if value != nil {
								opt["v"] = value
			}

			t.TextField(name, w, h, prop, opt, "", "", false)
			break
			}
		case "password":
			{
			if value != nil {
								opt["v"] = value
			}

			prop["password"] = "true"
			t.TextField(name, w, h, prop, opt, "", "", false)
			break
			}
		case "checkbox":
			{
			if !value != nil {
								break
			}

			t.CheckBox(name, w, checked, prop, opt, value, "", "", false)
			break
			}
		case "radio":
			{
			if !value != nil {
								break
			}

			t.RadioButton(name, w, prop, opt, value, checked, "", "", false)
			break
			}
		case "submit":
			{
			if !value != nil {
								value = "submit"
			}

			w = t.GetStringWidth(value) * 1.5
			h *= 1.6
			prop = map[string]interface{}{
				"lineWidth": 1,
				"borderStyle": "beveled",
				"fillColor": []float64{
					196,
					196,
					196,
				},
				"strokeColor": []float64{
					255,
					255,
					255,
				},
			}
			action := []interface{}{
			}
			action["S"] = "SubmitForm"
			action["F"] = t.form_action
			if t.form_enctype != "FDF" {
								action["Flags"] = []string{
									"ExportFormat",
								}
			}

			if t.form_mode == "get" {
								action["Flags"] = []string{
									"GetMethod",
								}
			}

			t.Button(name, w, h, value, action, prop, opt, "", "", false)
			break
			}
		case "reset":
			{
			if !value != nil {
								value = "reset"
			}

			w = t.GetStringWidth(value) * 1.5
			h *= 1.6
			prop = map[string]interface{}{
				"lineWidth": 1,
				"borderStyle": "beveled",
				"fillColor": []float64{
					196,
					196,
					196,
				},
				"strokeColor": []float64{
					255,
					255,
					255,
				},
			}
			t.Button(name, w, h, value, map[string]string{
				"S": "ResetForm",
			}, prop, opt, "", "", false)
			break
			}
		case "file":
			{
			prop["fileSelect"] = "true"
			t.TextField(name, w, h, prop, opt, "", "", false)
			if !value != nil {
								value = "*"
			}

			w = t.GetStringWidth(value) * 2
			h *= 1.2
			prop = map[string]interface{}{
				"lineWidth": 1,
				"borderStyle": "beveled",
				"fillColor": []float64{
					196,
					196,
					196,
				},
				"strokeColor": []float64{
					255,
					255,
					255,
				},
			}
			jsaction := "var f=this.getField(\'" + name + "\'); f.browseForFileToSubmit();"
			t.Button("FB_" + name, w, h, value, jsaction, prop, opt, "", "", false)
			break
			}
		case "hidden":
			{
			if value != nil {
								opt["v"] = value
			}

			opt["f"] = []string{
				"invisible",
				"hidden",
			}
			t.TextField(name, 0, 0, prop, opt, "", "", false)
			break
			}
		case "image":
			{
			// THIS TYPE MUST BE FIXED

			if tag["attribute"]["src"] != nil && !empty_string(tag["attribute"]["src"]) {
								img = tag["attribute"]["src"]
			} else {
								break
			}

			value = "img"
			// $opt['mk'] = array('i'=>$img, 'tp'=>1, 'if'=>array('sw'=>'A', 's'=>'A', 'fb'=>false));

			if tag["attribute"]["onclick"] != nil && !Empty(tag["attribute"]["onclick"]) {
								jsaction = tag["attribute"]["onclick"]
			} else {
								jsaction = ""
			}

			t.Button(name, w, h, value, jsaction, prop, opt, "", "", false)
			break
			}
		case "button":
			{
			if !value != nil {
								value = " "
			}

			w = t.GetStringWidth(value) * 1.5
			h *= 1.6
			prop = map[string]interface{}{
				"lineWidth": 1,
				"borderStyle": "beveled",
				"fillColor": []float64{
					196,
					196,
					196,
				},
				"strokeColor": []float64{
					255,
					255,
					255,
				},
			}
			if tag["attribute"]["onclick"] != nil && !Empty(tag["attribute"]["onclick"]) {
								jsaction = tag["attribute"]["onclick"]
			} else {
								jsaction = ""
			}

			t.Button(name, w, h, value, jsaction, prop, opt, "", "", false)
			break
			}
		}

		break
		}
	case "textarea":
		{
		prop = []interface{}{
		}
		opt = []interface{}{
		}
		if tag["attribute"]["readonly"] != nil && !empty_string(tag["attribute"]["readonly"]) {
						prop["readonly"] = true
		}

		if tag["attribute"]["name"] != nil && !empty_string(tag["attribute"]["name"]) {
						name = tag["attribute"]["name"]
		} else {
						break
		}

		if tag["attribute"]["value"] != nil && !empty_string(tag["attribute"]["value"]) {
						opt["v"] = tag["attribute"]["value"]
		}

		if tag["attribute"]["cols"] != nil && !empty_string(tag["attribute"]["cols"]) {
						w = IntVal(tag["attribute"]["cols"]) * t.GetStringWidth(Chr(32)) * 2
		} else {
						w = 40
		}

		if tag["attribute"]["rows"] != nil && !empty_string(tag["attribute"]["rows"]) {
						h = IntVal(tag["attribute"]["rows"]) * t.GetCellHeight(t.fontSize)
		} else {
						h = 10
		}

		prop["multiline"] = "true"
		t.TextField(name, w, h, prop, opt, "", "", false)
		break
		}
	case "select":
		{
		h = t.GetCellHeight(t.fontSize)
		if tag["attribute"]["size"] != nil && !empty_string(tag["attribute"]["size"]) {
						h *= tag["attribute"]["size"] + 1
		}

		prop = []interface{}{
		}
		opt = []interface{}{
		}
		if tag["attribute"]["name"] != nil && !empty_string(tag["attribute"]["name"]) {
						name = tag["attribute"]["name"]
		} else {
						break
		}

		w = 0
		if tag["attribute"]["opt"] != nil && !empty_string(tag["attribute"]["opt"]) {
						options = strings.Split("#!NwL!#", tag["attribute"]["opt"])
						values = []interface{}{
						}
						for _, val := range options {
							if strings.Index(val, "#!TaB!#") != false {
													opts = strings.Split("#!TaB!#", val)
													values = append(values, opts...)
													w = max(w, t.GetStringWidth(opts[1]))
							} else {
													values = append(values, val...)
													w = max(w, t.GetStringWidth(val))
							}
						}
		} else {
						break
		}

		w *= 2
		if tag["attribute"]["multiple"] != nil && tag["attribute"]["multiple"] = "multiple" {
						prop["multipleSelection"] = "true"
						t.ListBox(name, w, h, values, prop, opt, "", "", false)
		} else {
						t.ComboBox(name, w, h, values, prop, opt, "", "", false)
		}

		break
		}
	case "tcpdf":
		{
		if defined("K_TCPDF_CALLS_IN_HTML") && K_TCPDF_CALLS_IN_HTML == true {
						// Special tag used to call TCPDF methods
						// This tag is disabled by default by the K_TCPDF_CALLS_IN_HTML constant on TCPDF configuration file.
						// Please use this feature only if you are in control of the HTML content and you are sure that it does not contain any harmful code.
						if !Empty(tag["attribute"]["data"]) {
											tcpdf_tag_data = t.unserializeTCPDFtag(tag["attribute"]["data"])
											if t.allowedTCPDFtag(tcpdf_tag_data["m"]) {
																	call_user_func_array([]interface{}{
																		this,
																		tcpdf_tag_data["m"],
																	}, tcpdf_tag_data["p"])
											}
											t.newline = true
						}
		}

		break
		}
	default:
	}

	// define tags that support borders and background colors

	bordertags := []string{
		"blockquote",
		"br",
		"dd",
		"dl",
		"div",
		"dt",
		"h1",
		"h2",
		"h3",
		"h4",
		"h5",
		"h6",
		"hr",
		"li",
		"ol",
		"p",
		"pre",
		"ul",
		"tcpdf",
		"table",
	}
	if slices.Contains(bordertags, tag["value"]) {
				// set border
				dom[key]["borderposition"] = t.getBorderStartPosition()
	}

	if dom[key]["self"] && dom[key]["attribute"]["pagebreakafter"] != nil {
				pba = dom[key]["attribute"]["pagebreakafter"]
				// check for pagebreak
				if pba == "true" || pba == "left" || pba == "right" {
								// add a page (or trig AcceptPageBreak() for multicolumn mode)
								t.checkPageBreak(t.pageBreakTrigger + 1)
				}
				if pba == "left" && !t.rtl && t.page % 2 == 0 || t.rtl && t.page % 2 != 0 || pba == "right" && !t.rtl && t.page % 2 != 0 || t.rtl && t.page % 2 == 0 {
								// add a page (or trig AcceptPageBreak() for multicolumn mode)
								t.checkPageBreak(t.pageBreakTrigger + 1)
				}
	}

	return dom
}

func (t *TCPDF) closeHTMLTagHandler(dom interface{}, key float64, cell bool, maxbottomliney float64) interface{} {
		var pagemark string
	var pagemarkkey interface{}
	var deltath float64
	var ccode string
	var w interface{}
	var cellpos float64
	var pgendy float64
	var pagebuff string
	var h float64
	var deltacol float64
	var plendiff 
	var border_end interface{}
	var border_start interface{}
	var y float64
	var cborder map[string]map[string]interface{}
	var startcolumn float64
	var border map[string]map[string]interface{}
	var cn 
	var xmax float64
	var starty float64
	var prevtrkey interface{}
	var pre_h 
	var pend string
	var column float64
	var page float64
	var border_middle interface{}
	var endcolumn float64
	var endy float64
	var hbz float64
	var pagediff interface{}
	var pstart string
	var offsetlen interface{}
	var fill bool
	var startpage float64
	var hb float64
	var pba interface{}
	var position string
	var x float64
	var endpage float64
	maxbottomliney = 0
	tag := dom[key]
	parent := dom[dom[key]["parent"]]
	lasttag := !dom[key + 1] != nil || !dom[key + 2] != nil && dom[key + 1]["value"] == "marker"
	in_table_head := false
	// maximum x position (used to draw borders)

	if t.rtl {
				xmax = t.w
	} else {
				xmax = 0
	}

	if tag["block"] {
				hbz = 0
				// distance from y to line bottom
				hb = 0
				// vertical space between block tags
				// calculate vertical space for block tags
				if t.tagvspaces[tag["value"]][1]["h"] != nil && !Empty(t.tagvspaces[tag["value"]][1]["h"]) && t.tagvspaces[tag["value"]][1]["h"] >= 0 {
								pre_h = t.tagvspaces[tag["value"]][1]["h"]
				} else if parent["fontsize"] != nil {
								pre_h = t.GetCellHeight(parent["fontsize"] / t.k)
				} else {
								pre_h = t.GetCellHeight(t.fontSize)
				}
				if t.tagvspaces[tag["value"]][1]["n"] != nil {
								cn = t.tagvspaces[tag["value"]][1]["n"]
				} else if PregMatch(&ParamsPregMatch{Pattern: `[h][0-9]`, Input: tag["value"]}) > 0 {
								cn = 0.6
				} else {
								cn = 1
				}
				if !t.tagvspaces[tag["value"]] != nil && tag["value"] == "div" {
								hb = 0
				} else {
								hb = cn * pre_h
				}
				if maxbottomliney > t.pageBreakTrigger {
								hbz = t.GetCellHeight(t.fontSize)
				} else if t.y < maxbottomliney {
								hbz = maxbottomliney - t.y
				}
	}

	// Closing tag

	switch tag["value"] {
	case "tr":
		{
		table_el := dom[dom[key]["parent"]]["parent"]
		if !parent["endy"] != nil {
						dom[dom[key]["parent"]]["endy"] = t.y
						parent["endy"] = t.y
		}

		if !parent["endpage"] != nil {
						dom[dom[key]["parent"]]["endpage"] = t.page
						parent["endpage"] = t.page
		}

		if !parent["endcolumn"] != nil {
						dom[dom[key]["parent"]]["endcolumn"] = t.current_column
						parent["endcolumn"] = t.current_column
		}

		// update row-spanned cells

		if dom[table_el]["rowspans"] != nil {
						for k, trwsp := range dom[table_el]["rowspans"] {
							dom[table_el]["rowspans"][k]["rowspan"] -= 1
							if dom[table_el]["rowspans"][k]["rowspan"] == 0 {
													if dom[table_el]["rowspans"][k]["endpage"] == parent["endpage"] && dom[table_el]["rowspans"][k]["endcolumn"] == parent["endcolumn"] {
																				dom[dom[key]["parent"]]["endy"] = max(dom[table_el]["rowspans"][k]["endy"], parent["endy"])
													} else if dom[table_el]["rowspans"][k]["endpage"] > parent["endpage"] || dom[table_el]["rowspans"][k]["endcolumn"] > parent["endcolumn"] {
																				dom[dom[key]["parent"]]["endy"] = dom[table_el]["rowspans"][k]["endy"]
																				dom[dom[key]["parent"]]["endpage"] = dom[table_el]["rowspans"][k]["endpage"]
																				dom[dom[key]["parent"]]["endcolumn"] = dom[table_el]["rowspans"][k]["endcolumn"]
													}
							}
						}
						// report new endy and endpage to the rowspanned cells
						for k, trwsp := range dom[table_el]["rowspans"] {
							if dom[table_el]["rowspans"][k]["rowspan"] == 0 {
													dom[table_el]["rowspans"][k]["endpage"] = max(dom[table_el]["rowspans"][k]["endpage"], dom[dom[key]["parent"]]["endpage"])
													dom[dom[key]["parent"]]["endpage"] = dom[table_el]["rowspans"][k]["endpage"]
													dom[table_el]["rowspans"][k]["endcolumn"] = max(dom[table_el]["rowspans"][k]["endcolumn"], dom[dom[key]["parent"]]["endcolumn"])
													dom[dom[key]["parent"]]["endcolumn"] = dom[table_el]["rowspans"][k]["endcolumn"]
													dom[table_el]["rowspans"][k]["endy"] = max(dom[table_el]["rowspans"][k]["endy"], dom[dom[key]["parent"]]["endy"])
													dom[dom[key]["parent"]]["endy"] = dom[table_el]["rowspans"][k]["endy"]
							}
						}
						// update remaining rowspanned cells
						for k, trwsp := range dom[table_el]["rowspans"] {
							if dom[table_el]["rowspans"][k]["rowspan"] == 0 {
													dom[table_el]["rowspans"][k]["endpage"] = dom[dom[key]["parent"]]["endpage"]
													dom[table_el]["rowspans"][k]["endcolumn"] = dom[dom[key]["parent"]]["endcolumn"]
													dom[table_el]["rowspans"][k]["endy"] = dom[dom[key]["parent"]]["endy"]
							}
						}
		}

		prev_page := t.page
		t.SetPage(dom[dom[key]["parent"]]["endpage"])
		if t.num_columns > 1 {
						if prev_page < t.page && t.current_column == 0 && dom[dom[key]["parent"]]["endcolumn"] == t.num_columns - 1 || t.current_column == dom[dom[key]["parent"]]["endcolumn"] {
											// page jump
											t.SelectColumn(0)
											dom[dom[key]["parent"]]["endcolumn"] = 0
											dom[dom[key]["parent"]]["endy"] = t.y
						} else {
											t.SelectColumn(dom[dom[key]["parent"]]["endcolumn"])
											t.y = dom[dom[key]["parent"]]["endy"]
						}
		} else {
						t.y = dom[dom[key]["parent"]]["endy"]
		}

		if dom[table_el]["attribute"]["cellspacing"] != nil {
						t.y += t.GetHTMLUnitToUnits(dom[table_el]["attribute"]["cellspacing"], 1, "px")
		} else if dom[table_el]["border-spacing"] != nil {
						t.y += dom[table_el]["border-spacing"]["V"]
		}

		t.Ln(0, cell)
		if t.current_column == parent["startcolumn"] {
						t.x = parent["startx"]
		}

		// account for booklet mode

		if t.page > parent["startpage"] {
						if t.rtl && t.pagedim[t.page]["orm"] != t.pagedim[parent["startpage"]]["orm"] {
											t.x -= t.pagedim[t.page]["orm"] - t.pagedim[parent["startpage"]]["orm"]
						} else if !t.rtl && t.pagedim[t.page]["olm"] != t.pagedim[parent["startpage"]]["olm"] {
											t.x += t.pagedim[t.page]["olm"] - t.pagedim[parent["startpage"]]["olm"]
						}
		}

		break
		}
	case "tablehead":
		// closing tag used for the thead part

		in_table_head = true
		t.inthead = false
	case "table":
		{
		table_el = parent
		// set default border

		if table_el["attribute"]["border"] != nil && table_el["attribute"]["border"] > 0 {
						// set default border
						border = map[string]map[string]interface{}{
							"LTRB": map[string]interface{}{
								"width": t.getCSSBorderWidth(table_el["attribute"]["border"]),
								"cap": "square",
								"join": "miter",
								"dash": 0,
								"color": []float64{
									0,
									0,
									0,
								},
							},
						}
		} else {
						border = 0
		}

		default_border := border
		// fix bottom line alignment of last line before page break

		for j, trkey := range dom[dom[key]["parent"]]["trids"] {
			// update row-spanned cells

			if dom[dom[key]["parent"]]["rowspans"] != nil {
								for k, trwsp := range dom[dom[key]["parent"]]["rowspans"] {
									if prevtrkey != nil && trwsp["trid"] == prevtrkey && trwsp["mrowspan"] > 0 {
																dom[dom[key]["parent"]]["rowspans"][k]["trid"] = trkey
									}
									if dom[dom[key]["parent"]]["rowspans"][k]["trid"] == trkey {
																dom[dom[key]["parent"]]["rowspans"][k]["mrowspan"] -= 1
									}
								}
			}

			if prevtrkey != nil && dom[trkey]["startpage"] > dom[prevtrkey]["endpage"] {
								pgendy = t.pagedim[dom[prevtrkey]["endpage"]]["hk"] - t.pagedim[dom[prevtrkey]["endpage"]]["bm"]
								dom[prevtrkey]["endy"] = pgendy
								// update row-spanned cells
								if dom[dom[key]["parent"]]["rowspans"] != nil {
														for k, trwsp := range dom[dom[key]["parent"]]["rowspans"] {
															if trwsp["trid"] == prevtrkey && trwsp["mrowspan"] >= 0 && trwsp["endpage"] == dom[prevtrkey]["endpage"] {
																							dom[dom[key]["parent"]]["rowspans"][k]["endy"] = pgendy
																							dom[dom[key]["parent"]]["rowspans"][k]["mrowspan"] = -1
															}
														}
								}
			}

			prevtrkey = trkey
			table_el = dom[dom[key]["parent"]]
		}

		// for each row

		if !Empty(table_el["trids"]) {
						xmax = nil
		}

		for j, trkey := range table_el["trids"] {
			parent = dom[trkey]
			if !xmax != nil {
								xmax = parent["cellpos"][len(parent["cellpos"]) - 1]["endx"]
			}

			// for each cell on the row

			for k, cellpos := range parent["cellpos"] {
				if cellpos["rowspanid"] != nil && cellpos["rowspanid"] >= 0 {
										cellpos["startx"] = table_el["rowspans"][cellpos["rowspanid"]]["startx"]
										cellpos["endx"] = table_el["rowspans"][cellpos["rowspanid"]]["endx"]
										endy = table_el["rowspans"][cellpos["rowspanid"]]["endy"]
										startpage = table_el["rowspans"][cellpos["rowspanid"]]["startpage"]
										endpage = table_el["rowspans"][cellpos["rowspanid"]]["endpage"]
										startcolumn = table_el["rowspans"][cellpos["rowspanid"]]["startcolumn"]
										endcolumn = table_el["rowspans"][cellpos["rowspanid"]]["endcolumn"]
				} else {
										endy = parent["endy"]
										startpage = parent["startpage"]
										endpage = parent["endpage"]
										startcolumn = parent["startcolumn"]
										endcolumn = parent["endcolumn"]
				}

				if t.num_columns == 0 {
										t.num_columns = 1
				}

				if cellpos["border"] != nil {
										border = cellpos["border"]
				}

				if cellpos["bgcolor"] != nil && cellpos["bgcolor"] != false {
										t.SetFillColorArray(cellpos["bgcolor"])
										fill = true
				} else {
										fill = false
				}

				x = cellpos["startx"]
				y = parent["starty"]
				starty = y
				w = abs(cellpos["endx"] - cellpos["startx"])
				// get border modes

				border_start = getBorderMode(border, position = "start", t.opencell)
				border_end = getBorderMode(border, position = "end", t.opencell)
				border_middle = getBorderMode(border, position = "middle", t.opencell)
				// design borders around HTML cells.

				for page = startpage;page <= endpage;page++ {
					// for each page

					ccode = ""
					t.SetPage(page)
					if t.num_columns < 2 {
												// single-column mode
												t.x = x
												t.y = t.tMargin
					}

					// account for margin changes

					if page > startpage {
												if t.rtl && t.pagedim[page]["orm"] != t.pagedim[startpage]["orm"] {
																				t.x -= t.pagedim[page]["orm"] - t.pagedim[startpage]["orm"]
												} else if !t.rtl && t.pagedim[page]["olm"] != t.pagedim[startpage]["olm"] {
																				t.x += t.pagedim[page]["olm"] - t.pagedim[startpage]["olm"]
												}
					}

					if startpage == endpage {
												// single page
												deltacol = 0
												deltath = 0
												for column = startcolumn;column <= endcolumn;column++ {
													// for each column
													t.SelectColumn(column)
													if startcolumn == endcolumn {
																						// single column
																						cborder = border
																						h = endy - parent["starty"]
																						t.y = y
																						t.x = x
													} else if column == startcolumn {
																						// first column
																						cborder = border_start
																						t.y = starty
																						t.x = x
																						h = t.h - t.y - t.bMargin
																						if t.rtl {
																																deltacol = t.x + t.rMargin - t.w
																						} else {
																																deltacol = t.x - t.lMargin
																						}
													} else if column == endcolumn {
																						// end column
																						cborder = border_end
																						if t.columns[column]["th"]["\'" + page + "\'"] != nil {
																																t.y = t.columns[column]["th"]["\'" + page + "\'"]
																						}
																						t.x += deltacol
																						h = endy - t.y
													} else {
																						// middle column
																						cborder = border_middle
																						if t.columns[column]["th"]["\'" + page + "\'"] != nil {
																																t.y = t.columns[column]["th"]["\'" + page + "\'"]
																						}
																						t.x += deltacol
																						h = t.h - t.y - t.bMargin
													}
													ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
												}
												// end for each column
					} else if page == startpage {
												// first page
												deltacol = 0
												deltath = 0
												for column = startcolumn;column < t.num_columns;column++ {
													// for each column
													t.SelectColumn(column)
													if column == startcolumn {
																						// first column
																						cborder = border_start
																						t.y = starty
																						t.x = x
																						h = t.h - t.y - t.bMargin
																						if t.rtl {
																																deltacol = t.x + t.rMargin - t.w
																						} else {
																																deltacol = t.x - t.lMargin
																						}
													} else {
																						// middle column
																						cborder = border_middle
																						if t.columns[column]["th"]["\'" + page + "\'"] != nil {
																																t.y = t.columns[column]["th"]["\'" + page + "\'"]
																						}
																						t.x += deltacol
																						h = t.h - t.y - t.bMargin
													}
													ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
												}
												// end for each column
					} else if page == endpage {
												// last page
												deltacol = 0
												deltath = 0
												for column = 0;column <= endcolumn;column++ {
													// for each column
													t.SelectColumn(column)
													if column == endcolumn {
																						// end column
																						cborder = border_end
																						if t.columns[column]["th"]["\'" + page + "\'"] != nil {
																																t.y = t.columns[column]["th"]["\'" + page + "\'"]
																						}
																						t.x += deltacol
																						h = endy - t.y
													} else {
																						// middle column
																						cborder = border_middle
																						if t.columns[column]["th"]["\'" + page + "\'"] != nil {
																																t.y = t.columns[column]["th"]["\'" + page + "\'"]
																						}
																						t.x += deltacol
																						h = t.h - t.y - t.bMargin
													}
													ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
												}
												// end for each column
					} else {
												// middle page
												deltacol = 0
												deltath = 0
												for column = 0;column < t.num_columns;column++ {
													// for each column
													t.SelectColumn(column)
													cborder = border_middle
													if t.columns[column]["th"]["\'" + page + "\'"] != nil {
																						t.y = t.columns[column]["th"]["\'" + page + "\'"]
													}
													t.x += deltacol
													h = t.h - t.y - t.bMargin
													ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
												}
												// end for each column
					}

					if !Empty(cborder) || !Empty(fill) {
												offsetlen = len(ccode)
												// draw border and fill
												if t.inxobj {
																				// we are inside an XObject template
																				if end(t.xobjects[t.xobjid]["transfmrk"]) != false {
																													pagemarkkey = key(t.xobjects[t.xobjid]["transfmrk"])
																													pagemark = t.xobjects[t.xobjid]["transfmrk"][pagemarkkey]
																													t.xobjects[t.xobjid]["transfmrk"][pagemarkkey] += offsetlen
																				} else {
																													pagemark = t.xobjects[t.xobjid]["intmrk"]
																													t.xobjects[t.xobjid]["intmrk"] += offsetlen
																				}
																				pagebuff = t.xobjects[t.xobjid]["outdata"]
																				pstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: pagemark})
																				pend = Substr(&ParamsSubstr{s: pagebuff, start: pagemark})
																				t.xobjects[t.xobjid]["outdata"] = pstart + ccode + pend
												} else {
																				// draw border and fill
																				if end(t.transfmrk[t.page]) != false {
																													pagemarkkey = key(t.transfmrk[t.page])
																													pagemark = t.transfmrk[t.page][pagemarkkey]
																				} else if t.inFooter {
																													pagemark = t.footerpos[t.page]
																				} else {
																													pagemark = t.intmrk[t.page]
																				}
																				pagebuff = t.getPageBuffer(t.page)
																				pstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: pagemark})
																				pend = Substr(&ParamsSubstr{s: pagebuff, start: pagemark})
																				t.setPageBuffer(t.page, pstart + ccode + pend)
												}
					}

				}
				// end for each page

				// restore default border

				border = default_border
			}

			// end for each cell on the row

			if table_el["attribute"]["cellspacing"] != nil {
								t.y += t.GetHTMLUnitToUnits(table_el["attribute"]["cellspacing"], 1, "px")
			} else if table_el["border-spacing"] != nil {
								t.y += table_el["border-spacing"]["V"]
			}

			t.Ln(0, cell)
			t.x = parent["startx"]
			if endpage > startpage {
								if t.rtl && t.pagedim[endpage]["orm"] != t.pagedim[startpage]["orm"] {
														t.x += t.pagedim[endpage]["orm"] - t.pagedim[startpage]["orm"]
								} else if !t.rtl && t.pagedim[endpage]["olm"] != t.pagedim[startpage]["olm"] {
														t.x += t.pagedim[endpage]["olm"] - t.pagedim[startpage]["olm"]
								}
			}

		}

		if !in_table_head {
						// we are not inside a thead section
						t.cell_padding = ternary(table_el["old_cell_padding"] != nil,table_el["old_cell_padding"],nil)
						// reset row height
						t.ResetLastH()
						if t.page == t.numpages - 1 && t.pageopen[t.numpages] {
											plendiff = t.pagelen[t.numpages] - t.emptypagemrk[t.numpages]
											if plendiff > 0 && plendiff < 60 {
																	pagediff = Substr(&ParamsSubstr{s: t.getPageBuffer(t.numpages), start: t.emptypagemrk[t.numpages], length: plendiff})
																	if Substr(&ParamsSubstr{s: pagediff, start: 0, length: 5}) == "BT /F" {
																								// the difference is only a font setting
																								plendiff = 0
																	}
											}
											if plendiff == 0 {
																	// remove last blank page
																	t.DeletePage(t.numpages)
											}
						}
						if t.theadMargins["top"] != nil {
											// restore top margin
											t.tMargin = t.theadMargins["top"]
						}
						if !table_el["attribute"]["nested"] != nil || table_el["attribute"]["nested"] != "true" {
											// reset main table header
											t.thead = ""
											t.theadMargins = []interface{}{
											}
											t.pagedim[t.page]["tm"] = t.tMargin
						}
		}

		parent = table_el
		break
		}
	case "a":
		{
		t.hREF = []interface{}{
		}
		break
		}
	case "sup":
		{
		t.SetXY(t.GetX(), t.GetY() + 0.7 * parent["fontsize"] / t.k)
		break
		}
	case "sub":
		{
		t.SetXY(t.GetX(), t.GetY() - 0.3 * parent["fontsize"] / t.k)
		break
		}
	case "div":
		{
		t.addHTMLVertSpace(hbz, hb, cell, false, lasttag)
		break
		}
	case "blockquote":
		{
		if t.rtl {
						t.rMargin -= t.listindent
		} else {
						t.lMargin -= t.listindent
		}

		t.listindentlevel--
		t.addHTMLVertSpace(hbz, hb, cell, false, lasttag)
		break
		}
	case "p":
		{
		t.addHTMLVertSpace(hbz, hb, cell, false, lasttag)
		break
		}
	case "pre":
		{
		t.addHTMLVertSpace(hbz, hb, cell, false, lasttag)
		t.premode = false
		break
		}
	case "dl":
		{
		t.listnum--
		if t.listnum <= 0 {
						t.listnum = 0
						t.addHTMLVertSpace(hbz, hb, cell, false, lasttag)
		} else {
						t.addHTMLVertSpace(0, 0, cell, false, lasttag)
		}

		t.ResetLastH()
		break
		}
	case "dt":
		{
		t.lispacer = ""
		t.addHTMLVertSpace(0, 0, cell, false, lasttag)
		break
		}
	case "dd":
		{
		t.lispacer = ""
		if t.rtl {
						t.rMargin -= t.listindent
		} else {
						t.lMargin -= t.listindent
		}

		t.listindentlevel--
		t.addHTMLVertSpace(0, 0, cell, false, lasttag)
		break
		}
	case "ul":
	case "ol":
		{
		t.listnum--
		t.lispacer = ""
		if t.rtl {
						t.rMargin -= t.listindent
		} else {
						t.lMargin -= t.listindent
		}

		t.listindentlevel--
		if t.listnum <= 0 {
						t.listnum = 0
						t.addHTMLVertSpace(hbz, hb, cell, false, lasttag)
		} else {
						t.addHTMLVertSpace(0, 0, cell, false, lasttag)
		}

		t.ResetLastH()
		break
		}
	case "li":
		{
		t.lispacer = ""
		t.addHTMLVertSpace(0, 0, cell, false, lasttag)
		break
		}
	case "h1":
	case "h2":
	case "h3":
	case "h4":
	case "h5":
	case "h6":
		{
		t.addHTMLVertSpace(hbz, hb, cell, false, lasttag)
		break
		}
	case "form":
		{
		t.form_action = ""
		t.form_enctype = "application/x-www-form-urlencoded"
		break
		}
	default:
	}

	// draw border and background (if any)

	t.drawHTMLTagBorder(parent, xmax)
	if dom[dom[key]["parent"]]["attribute"]["pagebreakafter"] != nil {
				pba = dom[dom[key]["parent"]]["attribute"]["pagebreakafter"]
				// check for pagebreak
				if pba == "true" || pba == "left" || pba == "right" {
								// add a page (or trig AcceptPageBreak() for multicolumn mode)
								t.checkPageBreak(t.pageBreakTrigger + 1)
				}
				if pba == "left" && !t.rtl && t.page % 2 == 0 || t.rtl && t.page % 2 != 0 || pba == "right" && !t.rtl && t.page % 2 != 0 || t.rtl && t.page % 2 == 0 {
								// add a page (or trig AcceptPageBreak() for multicolumn mode)
								t.checkPageBreak(t.pageBreakTrigger + 1)
				}
	}

	t.tmprtl = false
	return dom
}

func (t *TCPDF) addHTMLVertSpace(hbz string, hb string, cell bool, firsttag bool, lasttag bool) {
		var hd float64
	hbz = 0
	hb = 0
	cell = false
	firsttag = false
	lasttag = false
	if firsttag {
				t.Ln(0, cell)
				t.htmlvspace = 0
				return
	}

	if lasttag {
				t.Ln(hbz, cell)
				t.htmlvspace = 0
				return
	}

	if hb < t.htmlvspace {
				hd = 0
	} else {
				hd = hb - t.htmlvspace
				t.htmlvspace = hb
	}

	t.Ln(hbz + hd, cell)
}

func (t *TCPDF) getBorderStartPosition() interface{} {
		var xmax float64
	if t.rtl {
				xmax = t.lMargin
	} else {
				xmax = t.w - t.rMargin
	}

	return map[string]float64{
		"page": t.page,
		"column": t.current_column,
		"x": t.x,
		"y": t.y,
		"xmax": xmax,
	}
}

func (t *TCPDF) drawHTMLTagBorder(tag float64, xmax float64) {
		var pagemark string
	var offsetlen interface{}
	var h float64
	var ccode string
	var pstart string
	var pagebuff string
	var column float64
	var cellspacing float64
	var clsp interface{}
	var old_bgcolor map[string]float64
	var pend string
	var pagemarkkey interface{}
	var cborder float64
	var position string
	var w float64
	if !tag["borderposition"] != nil {
				// nothing to draw
				return
	}

	prev_x := t.x
	prev_y := t.y
	prev_lasth := t.lasth
	border := 0
	fill := false
	t.lasth = 0
	if tag["border"] != nil && !Empty(tag["border"]) {
				// get border style
				border = tag["border"]
				if !empty_string(t.thead) && !t.inthead {
								// border for table header
								border = getBorderMode(border, position = "middle", t.opencell)
				}
	}

	if tag["bgcolor"] != nil && tag["bgcolor"] != false {
				// get background color
				old_bgcolor = t.bgcolor
				t.SetFillColorArray(tag["bgcolor"])
				fill = true
	}

	if !border && !fill {
				// nothing to draw
				return
	}

	if tag["attribute"]["cellspacing"] != nil {
				clsp = t.GetHTMLUnitToUnits(tag["attribute"]["cellspacing"], 1, "px")
				cellspacing = map[string]interface{}{
					"H": clsp,
					"V": clsp,
				}
	} else if tag["border-spacing"] != nil {
				cellspacing = tag["border-spacing"]
	} else {
				cellspacing = map[string]float64{
					"H": 0,
					"V": 0,
				}
	}

	if tag["value"] != "table" && IsArray(border) && !Empty(border) {
				// draw the border externally respect the sqare edge.
				border["mode"] = "ext"
	}

	if t.rtl {
				if xmax >= tag["borderposition"]["x"] {
								xmax = tag["borderposition"]["xmax"]
				}
				w = tag["borderposition"]["x"] - xmax
	} else {
				if xmax <= tag["borderposition"]["x"] {
								xmax = tag["borderposition"]["xmax"]
				}
				w = xmax - tag["borderposition"]["x"]
	}

	if w <= 0 {
				return
	}

	w += cellspacing["H"]
	startpage := tag["borderposition"]["page"]
	startcolumn := tag["borderposition"]["column"]
	x := tag["borderposition"]["x"]
	y := tag["borderposition"]["y"]
	endpage := t.page
	starty := tag["borderposition"]["y"] - cellspacing["V"]
	currentY := t.y
	t.x = x
	// get latest column

	endcolumn := t.current_column
	if t.num_columns == 0 {
				t.num_columns = 1
	}

	// get border modes

	border_start := getBorderMode(border, position = "start", t.opencell)
	border_end := getBorderMode(border, position = "end", t.opencell)
	border_middle := getBorderMode(border, position = "middle", t.opencell)
	// temporary disable page regions

	temp_page_regions := t.page_regions
	t.page_regions = []interface{}{
	}
	// design borders around HTML cells.

	for page := startpage;page <= endpage;page++ {
		// for each page

		ccode = ""
		t.SetPage(page)
		if t.num_columns < 2 {
						// single-column mode
						t.x = x
						t.y = t.tMargin
		}

		// account for margin changes

		if page > startpage {
						if t.rtl && t.pagedim[page]["orm"] != t.pagedim[startpage]["orm"] {
											t.x -= t.pagedim[page]["orm"] - t.pagedim[startpage]["orm"]
						} else if !t.rtl && t.pagedim[page]["olm"] != t.pagedim[startpage]["olm"] {
											t.x += t.pagedim[page]["olm"] - t.pagedim[startpage]["olm"]
						}
		}

		if startpage == endpage {
						// single page
						for column = startcolumn;column <= endcolumn;column++ {
							// for each column
							t.SelectColumn(column)
							if startcolumn == endcolumn {
													// single column
													cborder = border
													h = currentY - y + cellspacing["V"]
													t.y = starty
							} else if column == startcolumn {
													// first column
													cborder = border_start
													t.y = starty
													h = t.h - t.y - t.bMargin
							} else if column == endcolumn {
													// end column
													cborder = border_end
													h = currentY - t.y
							} else {
													// middle column
													cborder = border_middle
													h = t.h - t.y - t.bMargin
							}
							ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
						}
						// end for each column
		} else if page == startpage {
						// first page
						for column = startcolumn;column < t.num_columns;column++ {
							// for each column
							t.SelectColumn(column)
							if column == startcolumn {
													// first column
													cborder = border_start
													t.y = starty
													h = t.h - t.y - t.bMargin
							} else {
													// middle column
													cborder = border_middle
													h = t.h - t.y - t.bMargin
							}
							ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
						}
						// end for each column
		} else if page == endpage {
						// last page
						for column = 0;column <= endcolumn;column++ {
							// for each column
							t.SelectColumn(column)
							if column == endcolumn {
													// end column
													cborder = border_end
													h = currentY - t.y
							} else {
													// middle column
													cborder = border_middle
													h = t.h - t.y - t.bMargin
							}
							ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
						}
						// end for each column
		} else {
						// middle page
						for column = 0;column < t.num_columns;column++ {
							// for each column
							t.SelectColumn(column)
							cborder = border_middle
							h = t.h - t.y - t.bMargin
							ccode += t.getCellCode(w, h, "", cborder, 1, "", fill, "", 0, true) + "\n"
						}
						// end for each column
		}

		if cborder || fill {
						offsetlen = len(ccode)
						// draw border and fill
						if t.inxobj {
											// we are inside an XObject template
											if end(t.xobjects[t.xobjid]["transfmrk"]) != false {
																	pagemarkkey = key(t.xobjects[t.xobjid]["transfmrk"])
																	pagemark = t.xobjects[t.xobjid]["transfmrk"][pagemarkkey]
																	t.xobjects[t.xobjid]["transfmrk"][pagemarkkey] += offsetlen
											} else {
																	pagemark = t.xobjects[t.xobjid]["intmrk"]
																	t.xobjects[t.xobjid]["intmrk"] += offsetlen
											}
											pagebuff = t.xobjects[t.xobjid]["outdata"]
											pstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: pagemark})
											pend = Substr(&ParamsSubstr{s: pagebuff, start: pagemark})
											t.xobjects[t.xobjid]["outdata"] = pstart + ccode + pend
						} else {
											if end(t.transfmrk[t.page]) != false {
																	pagemarkkey = key(t.transfmrk[t.page])
																	pagemark = t.transfmrk[t.page][pagemarkkey]
											} else if t.inFooter {
																	pagemark = t.footerpos[t.page]
											} else {
																	pagemark = t.intmrk[t.page]
											}
											pagebuff = t.getPageBuffer(t.page)
											pstart = Substr(&ParamsSubstr{s: pagebuff, start: 0, length: pagemark})
											pend = Substr(&ParamsSubstr{s: pagebuff, start: pagemark})
											t.setPageBuffer(t.page, pstart + ccode + pend)
											t.bordermrk[t.page] += offsetlen
											t.cntmrk[t.page] += offsetlen
						}
		}

	}
	// end for each page

	// restore page regions

	t.page_regions = temp_page_regions
	if old_bgcolor != nil {
				// restore background color
				t.SetFillColorArray(old_bgcolor)
	}

	// restore pointer position

	t.x = prev_x
	t.y = prev_y
	t.lasth = prev_lasth
}

func (t *TCPDF) SetLIsymbol(symbol string) {
		symbol = "!"
	// check for custom image symbol

	if Substr(&ParamsSubstr{s: symbol, start: 0, length: 4}) == "img|" {
				t.lisymbol = symbol
				return
	}

	symbol = strings.ToLower(symbol)
	valid_symbols := []string{
		"!",
		"#",
		"disc",
		"circle",
		"square",
		"1",
		"decimal",
		"decimal-leading-zero",
		"i",
		"lower-roman",
		"I",
		"upper-roman",
		"a",
		"lower-alpha",
		"lower-latin",
		"A",
		"upper-alpha",
		"upper-latin",
		"lower-greek",
	}
	if slices.Contains(valid_symbols, symbol) {
				t.lisymbol = symbol
	} else {
				t.lisymbol = ""
	}

}

func (t *TCPDF) SetBooklet(booklet bool, inner float64, outer float64) {
		booklet = true
	inner = -1
	outer = -1
	t.booklet = booklet
	if inner >= 0 {
				t.lMargin = inner
	}

	if outer >= 0 {
				t.rMargin = outer
	}

}

func (t *TCPDF) swapMargins(reverse bool) {
		var deltam float64
	var mtemp float64
	reverse = true
	if reverse {
				// swap left and right margins
				mtemp = t.original_lMargin
				t.original_lMargin = t.original_rMargin
				t.original_rMargin = mtemp
				deltam = t.original_lMargin - t.original_rMargin
				t.lMargin += deltam
				t.rMargin -= deltam
	}

}

func (t *TCPDF) SetHtmlVSpace(tagvs interface{}) {
		t.tagvspaces = tagvs
}

func (t *TCPDF) SetListIndentWidth(width float64) {
		return t.customlistindent = FloatVal(width)
}

func (t *TCPDF) SetOpenCell(isopen bool) {
		t.opencell = isopen
}

func (t *TCPDF) SetHtmlLinksStyle(color interface{}, fontstyle string) {
		color = []float64{0,0,255}
	fontstyle = "U"
	t.htmlLinkColorArray = color
	t.htmlLinkFontStyle = fontstyle
}

func (t *TCPDF) GetHTMLUnitToUnits(htmlval string, refsize string, defaultunit string, points bool) float64 {
		var munit *[]interface{}
	var mnum *[]interface{}
	var k float64
	refsize = 1
	defaultunit = "px"
	points = false
	supportedunits := []string{
		"%",
		"em",
		"ex",
		"px",
		"in",
		"cm",
		"mm",
		"pc",
		"pt",
	}
	retval := 0
	value := 0
	unit := "px"
	if points {
				k = 1
	} else {
				k = t.k
	}

	if slices.Contains(supportedunits, defaultunit) {
				unit = defaultunit
	}

	if is_numeric(htmlval) {
				value = FloatVal(htmlval)
	} else if PregMatch(&ParamsPregMatch{Pattern: `([0-9\.\-\+]+)`, Input: htmlval, Matches: &mnum}) {
				value = FloatVal(mnum[1])
				if PregMatch(&ParamsPregMatch{Pattern: `([a-z%]+)`, Input: htmlval, Matches: &munit})== 1 {
								if slices.Contains(supportedunits, munit[1]) {
													unit = munit[1]
								}
				}
	}

	switch unit {
	case "%":
		{
		retval = value * refsize / 100
		break
		}
	case "em":
		{
		retval = value * refsize
		break
		}
	case "ex":
		{
		retval = value * refsize / 2
		break
		}
	case "in":
		{
		retval = value * t.dpi / k
		break
		}
	case "cm":
		{
		retval = value / 2.54 * t.dpi / k
		break
		}
	case "mm":
		{
		retval = value / 25.4 * t.dpi / k
		break
		}
	case "pc":
		{
		retval = value * 12 / k
		break
		}
	case "pt":
		{
		retval = value / k
		break
		}
	case "px":
		{
		retval = t.PixelsToUnits(value)
		if points {
						retval *= t.k
		}

		break
		}
	}

	return retval
}

func (t *TCPDF) putHtmlListBullet(listdepth float64, listtype string, size float64) {
		var img interface{}
	var deftypes []string
	var h interface{}
	listtype = ""
	size = 10
	if t.state != 2 {
				return
	}

	size /= t.k
	fill := ""
	bgcolor := t.bgcolor
	color := t.fgcolor
	strokecolor := t.strokecolor
	width := 0
	textitem := ""
	tmpx := t.x
	lspace := t.GetStringWidth("  ")
	if listtype == "^" {
				// special symbol used for avoid justification of rect bullet
				t.lispacer = ""
				return
	} else if listtype == "!" {
				// set default list type for unordered list
				deftypes = []string{
					"disc",
					"circle",
					"square",
				}
				listtype = deftypes[listdepth - 1 % 3]
	} else if listtype == "#" {
				// set default list type for ordered list
				listtype = "decimal"
	} else if Substr(&ParamsSubstr{s: listtype, start: 0, length: 4}) == "img|" {
				// custom image type ('img|type|width|height|image.ext')
				img = strings.Split("|", listtype)
				listtype = "img"
	}

	switch listtype {
	case "none":
		{
		break
		}
	case "disc":
		{
		r := size / 6
		lspace += 2 * r
		if t.rtl {
						t.x += lspace
		} else {
						t.x -= lspace
		}

		t.Circle(t.x + r, t.y + t.lasth / 2, r, 0, 360, "F", []interface{}{
		}, color, 8)
		break
		}
	case "circle":
		{
		r = size / 6
		lspace += 2 * r
		if t.rtl {
						t.x += lspace
		} else {
						t.x -= lspace
		}

		prev_line_style := t.linestyleWidth + " " + t.linestyleCap + " " + t.linestyleJoin + " " + t.linestyleDash + " " + t.drawColor
		new_line_style := map[string]interface{}{
			"width": r / 3,
			"cap": "butt",
			"join": "miter",
			"dash": 0,
			"phase": 0,
			"color": color,
		}
		t.Circle(t.x + r, t.y + t.lasth / 2, r * 1 - 1 / 6, 0, 360, "D", new_line_style, []interface{}{
		}, 8)
		t._out(prev_line_style)
		// restore line settings

		break
		}
	case "square":
		{
		l := size / 3
		lspace += l
		if t.rtl {
						t.x += lspace
		} else {
						t.x -= lspace
		}

		t.Rect(t.x, t.y + t.lasth - l / 2, l, l, "F", []interface{}{
		}, color)
		break
		}
	case "img":
		{
		// 1=>type, 2=>width, 3=>height, 4=>image.ext

		lspace += img[2]
		if t.rtl {
						t.x += lspace
		} else {
						t.x -= lspace
		}

		imgtype := strings.ToLower(img[1])
		prev_y := t.y
		switch imgtype {
		case "svg":
			{
			t.ImageSVG(img[4], t.x, t.y + t.lasth - img[3] / 2, img[2], img[3], "", "T", "", 0, false)
			break
			}
		case "ai":
		case "eps":
			{
			t.ImageEps(img[4], t.x, t.y + t.lasth - img[3] / 2, img[2], img[3], "", true, "T", "", 0, false)
			break
			}
		default:
		}

		t.y = prev_y
		break
		}
	case "1":
	case "decimal":
		{
		textitem = t.listcount[t.listnum]
		break
		}
	case "decimal-leading-zero":
		{
		textitem = fmt.Sprintf("%02d", t.listcount[t.listnum])
		break
		}
	case "i":
	case "lower-roman":
		{
		textitem = strings.ToLower(intToRoman(t.listcount[t.listnum]))
		break
		}
	case "I":
	case "upper-roman":
		{
		textitem = intToRoman(t.listcount[t.listnum])
		break
		}
	case "a":
	case "lower-alpha":
	case "lower-latin":
		{
		textitem = Chr(97 + t.listcount[t.listnum] - 1)
		break
		}
	case "A":
	case "upper-alpha":
	case "upper-latin":
		{
		textitem = Chr(65 + t.listcount[t.listnum] - 1)
		break
		}
	case "lower-greek":
		{
		textitem = unichr(945 + t.listcount[t.listnum] - 1, t.isunicode)
		break
		}
	default:
	}

	if !empty_string(textitem) {
				// Check whether we need a new page or new column
				prev_y = t.y
				h = t.GetCellHeight(t.fontSize)
				if t.checkPageBreak(h) || t.y < prev_y {
								tmpx = t.x
				}
				// print ordered item
				if t.rtl {
								textitem = "." + textitem
				} else {
								textitem = textitem + "."
				}
				lspace += t.GetStringWidth(textitem)
				if t.rtl {
								t.x += lspace
				} else {
								t.x -= lspace
				}
				t.Write(t.lasth, textitem, "", false, "", false, 0, false)
	}

	t.x = tmpx
	t.lispacer = "^"
	// restore colors

	t.SetFillColorArray(bgcolor)
	t.SetDrawColorArray(strokecolor)
	t.(color)
}

func (t *TCPDF) getGraphicVars() interface{} {
		grapvars := map[string]interface{}{
		"FontFamily": t.fontFamily,
		"FontStyle": t.fontStyle,
		"FontSizePt": t.fontSizePt,
		"rMargin": t.rMargin,
		"lMargin": t.lMargin,
		"cell_padding": t.cell_padding,
		"cell_margin": t.cell_margin,
		"LineWidth": t.lineWidth,
		"linestyleWidth": t.linestyleWidth,
		"linestyleCap": t.linestyleCap,
		"linestyleJoin": t.linestyleJoin,
		"linestyleDash": t.linestyleDash,
		"textrendermode": t.textrendermode,
		"textstrokewidth": t.textstrokewidth,
		"DrawColor": t.drawColor,
		"FillColor": t.fillColor,
		"TextColor": t.textColor,
		"ColorFlag": t.colorFlag,
		"bgcolor": t.bgcolor,
		"fgcolor": t.fgcolor,
		"htmlvspace": t.htmlvspace,
		"listindent": t.listindent,
		"listindentlevel": t.listindentlevel,
		"listnum": t.listnum,
		"listordered": t.listordered,
		"listcount": t.listcount,
		"lispacer": t.lispacer,
		"cell_height_ratio": t.cell_height_ratio,
		"font_stretching": t.font_stretching,
		"font_spacing": t.font_spacing,
		"alpha": t.alpha,
		"lasth": t.lasth,
		"tMargin": t.tMargin,
		"bMargin": t.bMargin,
		"AutoPageBreak": t.autoPageBreak,
		"PageBreakTrigger": t.pageBreakTrigger,
		"x": t.x,
		"y": t.y,
		"w": t.w,
		"h": t.h,
		"wPt": t.wPt,
		"hPt": t.hPt,
		"fwPt": t.fwPt,
		"fhPt": t.fhPt,
		"page": t.page,
		"current_column": t.current_column,
		"num_columns": t.num_columns,
	}
	return grapvars
}

func (t *TCPDF) setGraphicVars(gvars interface{}, extended bool) {
		extended = false
	if t.state != 2 {
				return
	}

	t.fontFamily = gvars["FontFamily"]
	t.fontStyle = gvars["FontStyle"]
	t.fontSizePt = gvars["FontSizePt"]
	t.rMargin = gvars["rMargin"]
	t.lMargin = gvars["lMargin"]
	t.cell_padding = gvars["cell_padding"]
	t.cell_margin = gvars["cell_margin"]
	t.lineWidth = gvars["LineWidth"]
	t.linestyleWidth = gvars["linestyleWidth"]
	t.linestyleCap = gvars["linestyleCap"]
	t.linestyleJoin = gvars["linestyleJoin"]
	t.linestyleDash = gvars["linestyleDash"]
	t.textrendermode = gvars["textrendermode"]
	t.textstrokewidth = gvars["textstrokewidth"]
	t.drawColor = gvars["DrawColor"]
	t.fillColor = gvars["FillColor"]
	t.textColor = gvars["TextColor"]
	t.colorFlag = gvars["ColorFlag"]
	t.bgcolor = gvars["bgcolor"]
	t.fgcolor = gvars["fgcolor"]
	t.htmlvspace = gvars["htmlvspace"]
	t.listindent = gvars["listindent"]
	t.listindentlevel = gvars["listindentlevel"]
	t.listnum = gvars["listnum"]
	t.listordered = gvars["listordered"]
	t.listcount = gvars["listcount"]
	t.lispacer = gvars["lispacer"]
	t.cell_height_ratio = gvars["cell_height_ratio"]
	t.font_stretching = gvars["font_stretching"]
	t.font_spacing = gvars["font_spacing"]
	t.alpha = gvars["alpha"]
	if extended {
				// restore extended values
				t.lasth = gvars["lasth"]
				t.tMargin = gvars["tMargin"]
				t.bMargin = gvars["bMargin"]
				t.autoPageBreak = gvars["AutoPageBreak"]
				t.pageBreakTrigger = gvars["PageBreakTrigger"]
				t.x = gvars["x"]
				t.y = gvars["y"]
				t.w = gvars["w"]
				t.h = gvars["h"]
				t.wPt = gvars["wPt"]
				t.hPt = gvars["hPt"]
				t.fwPt = gvars["fwPt"]
				t.fhPt = gvars["fhPt"]
				t.page = gvars["page"]
				t.current_column = gvars["current_column"]
				t.num_columns = gvars["num_columns"]
	}

	t._out("" + t.linestyleWidth + " " + t.linestyleCap + " " + t.linestyleJoin + " " + t.linestyleDash + " " + t.drawColor + " " + t.fillColor + "")
	if !empty_string(t.fontFamily) {
				t.SetFont(t.fontFamily, t.fontStyle, t.fontSizePt)
	}

}

func (t *TCPDF) _outSaveGraphicsState() {
		t._out("q")
}

func (t *TCPDF) _outRestoreGraphicsState() {
		t._out("Q")
}

func (t *TCPDF) setBuffer(data string) {
		t.bufferlen += len(data)
	t.buffer += data
}

func (t *TCPDF) replaceBuffer(data string) {
		t.bufferlen = len(data)
	t.buffer = data
}

func (t *TCPDF) getBuffer() string {
		return t.buffer
}

func (t *TCPDF) setPageBuffer(page float64, data string, append bool) {
		append = false
	if append {
				t.pages[page] += data
	} else {
				t.pages[page] = data
	}

	if append && t.pagelen[page] != nil {
				t.pagelen[page] += len(data)
	} else {
				t.pagelen[page] = len(data)
	}

}

func (t *TCPDF) getPageBuffer(page float64) string {
		if t.pages[page] != nil {
				return t.pages[page]
	}

	return false
}

func (t *TCPDF) setImageBuffer(image string, data interface{}) float64 {
		if data["i"] = array_search(image, t.imagekeys) == FALSE {
				t.imagekeys[t.numimages] = image
				data["i"] = t.numimages
				t.numimages++
	}

	t.images[image] = data
	return data["i"]
}

func (t *TCPDF) setImageSubBuffer(image string, key string, data interface{}) {
		if !t.images[image] != nil {
				t.setImageBuffer(image, []interface{}{
				})
	}

	t.images[image][key] = data
}

func (t *TCPDF) getImageBuffer(image string) interface{} {
		if t.images[image] != nil {
				return t.images[image]
	}

	return false
}

func (t *TCPDF) setFontBuffer(font string, data interface{}) {
		t.fonts[font] = data
	if !slices.Contains(t.fontkeys, font) {
				fontkeys = append(fontkeys, font...)
				// store object ID for current font
				t.n++
				t.font_obj_ids[font] = t.n
				t.setFontSubBuffer(font, "n", t.n)
	}

}

func (t *TCPDF) setFontSubBuffer(font string, key string, data interface{}) {
		if !t.fonts[font] != nil {
				t.setFontBuffer(font, []interface{}{
				})
	}

	t.fonts[font][key] = data
}

func (t *TCPDF) getFontBuffer(font string) interface{} {
		if t.fonts[font] != nil {
				return t.fonts[font]
	}

	return false
}

func (t *TCPDF) MovePage(frompage float64, topage float64) bool {
		var tmpfooterpos 
	var pagenum float64
	var j float64
	var tmptransfmrk 
	var tmpfooterlen 
	var newjs string
	var newpage float64
	var i float64
	var tmpannots float64
	if frompage > t.numpages || frompage <= topage {
				return false
	}

	if frompage == t.page {
				// close the page before moving it
				t.EndPage()
	}

	// move all page-related states

	tmppage := t.getPageBuffer(frompage)
	tmppagedim := t.pagedim[frompage]
	tmppagelen := t.pagelen[frompage]
	tmpintmrk := t.intmrk[frompage]
	tmpbordermrk := t.bordermrk[frompage]
	tmpcntmrk := t.cntmrk[frompage]
	tmppageobjects := t.pageobjects[frompage]
	if t.footerpos[frompage] != nil {
				tmpfooterpos = t.footerpos[frompage]
	}

	if t.footerlen[frompage] != nil {
				tmpfooterlen = t.footerlen[frompage]
	}

	if t.transfmrk[frompage] != nil {
				tmptransfmrk = t.transfmrk[frompage]
	}

	if t.pageAnnots[frompage] != nil {
				tmpannots = t.pageAnnots[frompage]
	}

	if t.newpagegroup != nil && !Empty(t.newpagegroup) {
				for i = frompage;i > topage;i-- {
					if t.newpagegroup[i] != nil && i + t.pagegroups[t.newpagegroup[i]] > frompage {
										t.pagegroups[t.newpagegroup[i]]--
										break
					}
				}
				for i = topage;i > 0;i-- {
					if t.newpagegroup[i] != nil && i + t.pagegroups[t.newpagegroup[i]] > topage {
										t.pagegroups[t.newpagegroup[i]]++
										break
					}
				}
	}

	for i = frompage;i > topage;i-- {
		j = i - 1
		// shift pages down

		t.setPageBuffer(i, t.getPageBuffer(j))
		t.pagedim[i] = t.pagedim[j]
		t.pagelen[i] = t.pagelen[j]
		t.intmrk[i] = t.intmrk[j]
		t.bordermrk[i] = t.bordermrk[j]
		t.cntmrk[i] = t.cntmrk[j]
		t.pageobjects[i] = t.pageobjects[j]
		if t.footerpos[j] != nil {
						t.footerpos[i] = t.footerpos[j]
		} else if t.footerpos[i] != nil {
						delete(t.footerpos, i)
		}

		if t.footerlen[j] != nil {
						t.footerlen[i] = t.footerlen[j]
		} else if t.footerlen[i] != nil {
						delete(t.footerlen, i)
		}

		if t.transfmrk[j] != nil {
						t.transfmrk[i] = t.transfmrk[j]
		} else if t.transfmrk[i] != nil {
						delete(t.transfmrk, i)
		}

		if t.pageAnnots[j] != nil {
						t.pageAnnots[i] = t.pageAnnots[j]
		} else if t.pageAnnots[i] != nil {
						delete(t.pageAnnots, i)
		}

		if t.newpagegroup[j] != nil {
						t.newpagegroup[i] = t.newpagegroup[j]
						delete(t.newpagegroup, j)
		}

		if t.currpagegroup == j {
						t.currpagegroup = i
		}

	}
	t.setPageBuffer(topage, tmppage)
	t.pagedim[topage] = tmppagedim
	t.pagelen[topage] = tmppagelen
	t.intmrk[topage] = tmpintmrk
	t.bordermrk[topage] = tmpbordermrk
	t.cntmrk[topage] = tmpcntmrk
	t.pageobjects[topage] = tmppageobjects
	if tmpfooterpos != nil {
				t.footerpos[topage] = tmpfooterpos
	} else if t.footerpos[topage] != nil {
				delete(t.footerpos, topage)
	}

	if tmpfooterlen != nil {
				t.footerlen[topage] = tmpfooterlen
	} else if t.footerlen[topage] != nil {
				delete(t.footerlen, topage)
	}

	if tmptransfmrk != nil {
				t.transfmrk[topage] = tmptransfmrk
	} else if t.transfmrk[topage] != nil {
				delete(t.transfmrk, topage)
	}

	if tmpannots != nil {
				t.pageAnnots[topage] = tmpannots
	} else if t.pageAnnots[topage] != nil {
				delete(t.pageAnnots, topage)
	}

	// adjust outlines

	tmpoutlines := t.outlines
	for key, outline := range tmpoutlines {
		if !outline["f"] {
						if outline["p"] >= topage && outline["p"] < frompage {
											t.outlines[key]["p"] = outline["p"] + 1
						} else if outline["p"] == frompage {
											t.outlines[key]["p"] = topage
						}
		}

	}

	// adjust dests

	tmpdests := t.dests
	for key, dest := range tmpdests {
		if !dest["f"] {
						if dest["p"] >= topage && dest["p"] < frompage {
											t.dests[key]["p"] = dest["p"] + 1
						} else if dest["p"] == frompage {
											t.dests[key]["p"] = topage
						}
		}

	}

	// adjust links

	tmplinks := t.links
	for key, link := range tmplinks {
		if !link["f"] {
						if link["p"] >= topage && link["p"] < frompage {
											t.links[key]["p"] = link["p"] + 1
						} else if link["p"] == frompage {
											t.links[key]["p"] = topage
						}
		}

	}

	// adjust javascript

	jfrompage := frompage
	jtopage := topage
	if preg_match_all("/this\.addField\(\'([^\']*)\',\'([^\']*)\',([0-9]+)/", t.javascript, pamatch) > 0 {
				for pk, pmatch := range pamatch[0] {
					pagenum = IntVal(pamatch[3][pk]) + 1
					if pagenum >= jtopage && pagenum < jfrompage {
										newpage = pagenum + 1
					} else if pagenum == jfrompage {
										newpage = jtopage
					} else {
										newpage = pagenum
					}
					newpage--
					newjs = "this.addField(\'" + pamatch[1][pk] + "\',\'" + pamatch[2][pk] + "\'," + newpage
					t.javascript = strings.ReplaceAll(t.javascript, pmatch, newjs)
				}
				pamatch = nil
	}

	// return to last page

	t.LastPage(true)
	return true
}

func (t *TCPDF) DeletePage(page float64) bool {
		var newjs string
	var newpage float64
	var pagenum float64
	var j float64
	var i float64
	if page < 1 || page > t.numpages {
				return false
	}

	// delete current page

	delete(t.pages, page)
	delete(t.pagedim, page)
	delete(t.pagelen, page)
	delete(t.intmrk, page)
	delete(t.bordermrk, page)
	delete(t.cntmrk, page)
	for _, oid := range t.pageobjects[page] {
		if t.offsets[oid] != nil {
						delete(t.offsets, oid)
		}

	}

	delete(t.pageobjects, page)
	if t.footerpos[page] != nil {
				delete(t.footerpos, page)
	}

	if t.footerlen[page] != nil {
				delete(t.footerlen, page)
	}

	if t.transfmrk[page] != nil {
				delete(t.transfmrk, page)
	}

	if t.pageAnnots[page] != nil {
				delete(t.pageAnnots, page)
	}

	if t.newpagegroup != nil && !Empty(t.newpagegroup) {
				for i = page;i > 0;i-- {
					if t.newpagegroup[i] != nil && i + t.pagegroups[t.newpagegroup[i]] > page {
										t.pagegroups[t.newpagegroup[i]]--
										break
					}
				}
	}

	if t.pageopen[page] != nil {
				delete(t.pageopen, page)
	}

	if page < t.numpages {
				// update remaining pages
				for i = page;i < t.numpages;i++ {
					j = i + 1
					// shift pages
					t.setPageBuffer(i, t.getPageBuffer(j))
					t.pagedim[i] = t.pagedim[j]
					t.pagelen[i] = t.pagelen[j]
					t.intmrk[i] = t.intmrk[j]
					t.bordermrk[i] = t.bordermrk[j]
					t.cntmrk[i] = t.cntmrk[j]
					t.pageobjects[i] = t.pageobjects[j]
					if t.footerpos[j] != nil {
										t.footerpos[i] = t.footerpos[j]
					} else if t.footerpos[i] != nil {
										delete(t.footerpos, i)
					}
					if t.footerlen[j] != nil {
										t.footerlen[i] = t.footerlen[j]
					} else if t.footerlen[i] != nil {
										delete(t.footerlen, i)
					}
					if t.transfmrk[j] != nil {
										t.transfmrk[i] = t.transfmrk[j]
					} else if t.transfmrk[i] != nil {
										delete(t.transfmrk, i)
					}
					if t.pageAnnots[j] != nil {
										t.pageAnnots[i] = t.pageAnnots[j]
					} else if t.pageAnnots[i] != nil {
										delete(t.pageAnnots, i)
					}
					if t.newpagegroup[j] != nil {
										t.newpagegroup[i] = t.newpagegroup[j]
										delete(t.newpagegroup, j)
					}
					if t.currpagegroup == j {
										t.currpagegroup = i
					}
					if t.pageopen[j] != nil {
										t.pageopen[i] = t.pageopen[j]
					} else if t.pageopen[i] != nil {
										delete(t.pageopen, i)
					}
				}
				// remove last page
				delete(t.pages, t.numpages)
				delete(t.pagedim, t.numpages)
				delete(t.pagelen, t.numpages)
				delete(t.intmrk, t.numpages)
				delete(t.bordermrk, t.numpages)
				delete(t.cntmrk, t.numpages)
				for _, oid := range t.pageobjects[t.numpages] {
					if t.offsets[oid] != nil {
										delete(t.offsets, oid)
					}
				}
				delete(t.pageobjects, t.numpages)
				if t.footerpos[t.numpages] != nil {
								delete(t.footerpos, t.numpages)
				}
				if t.footerlen[t.numpages] != nil {
								delete(t.footerlen, t.numpages)
				}
				if t.transfmrk[t.numpages] != nil {
								delete(t.transfmrk, t.numpages)
				}
				if t.pageAnnots[t.numpages] != nil {
								delete(t.pageAnnots, t.numpages)
				}
				if t.newpagegroup[t.numpages] != nil {
								delete(t.newpagegroup, t.numpages)
				}
				if t.currpagegroup == t.numpages {
								t.currpagegroup = t.numpages - 1
				}
				if t.pagegroups[t.numpages] != nil {
								delete(t.pagegroups, t.numpages)
				}
				if t.pageopen[t.numpages] != nil {
								delete(t.pageopen, t.numpages)
				}
	}

	t.numpages--
	t.page = t.numpages
	// adjust outlines

	tmpoutlines := t.outlines
	for key, outline := range tmpoutlines {
		if !outline["f"] {
						if outline["p"] > page {
											t.outlines[key]["p"] = outline["p"] - 1
						} else if outline["p"] == page {
											delete(t.outlines, key)
						}
		}

	}

	// adjust dests

	tmpdests := t.dests
	for key, dest := range tmpdests {
		if !dest["f"] {
						if dest["p"] > page {
											t.dests[key]["p"] = dest["p"] - 1
						} else if dest["p"] == page {
											delete(t.dests, key)
						}
		}

	}

	// adjust links

	tmplinks := t.links
	for key, link := range tmplinks {
		if !link["f"] {
						if link["p"] > page {
											t.links[key]["p"] = link["p"] - 1
						} else if link["p"] == page {
											delete(t.links, key)
						}
		}

	}

	// adjust javascript

	jpage := page
	if preg_match_all("/this\.addField\(\'([^\']*)\',\'([^\']*)\',([0-9]+)/", t.javascript, pamatch) > 0 {
				for pk, pmatch := range pamatch[0] {
					pagenum = IntVal(pamatch[3][pk]) + 1
					if pagenum >= jpage {
										newpage = pagenum - 1
					} else if pagenum == jpage {
										newpage = 1
					} else {
										newpage = pagenum
					}
					newpage--
					newjs = "this.addField(\'" + pamatch[1][pk] + "\',\'" + pamatch[2][pk] + "\'," + newpage
					t.javascript = strings.ReplaceAll(t.javascript, pmatch, newjs)
				}
				pamatch = nil
	}

	// return to last page

	if t.numpages > 0 {
				t.LastPage(true)
	}

	return true
}

func (t *TCPDF) CopyPage(page float64) bool {
		page = 0
	if page == 0 {
				// default value
				page = t.page
	}

	if page < 1 || page > t.numpages {
				return false
	}

	// close the last page

	t.EndPage()
	// copy all page-related states

	t.numpages++
	t.page = t.numpages
	t.setPageBuffer(t.page, t.getPageBuffer(page))
	t.pagedim[t.page] = t.pagedim[page]
	t.pagelen[t.page] = t.pagelen[page]
	t.intmrk[t.page] = t.intmrk[page]
	t.bordermrk[t.page] = t.bordermrk[page]
	t.cntmrk[t.page] = t.cntmrk[page]
	t.pageobjects[t.page] = t.pageobjects[page]
	t.pageopen[t.page] = false
	if t.footerpos[page] != nil {
				t.footerpos[t.page] = t.footerpos[page]
	}

	if t.footerlen[page] != nil {
				t.footerlen[t.page] = t.footerlen[page]
	}

	if t.transfmrk[page] != nil {
				t.transfmrk[t.page] = t.transfmrk[page]
	}

	if t.pageAnnots[page] != nil {
				t.pageAnnots[t.page] = t.pageAnnots[page]
	}

	if t.newpagegroup[page] != nil {
				// start a new group
				t.newpagegroup[t.page] = sizeof(t.newpagegroup) + 1
				t.currpagegroup = t.newpagegroup[t.page]
				t.pagegroups[t.currpagegroup] = 1
	} else if t.currpagegroup != nil && t.currpagegroup > 0 {
				t.pagegroups[t.currpagegroup]++
	}

	// copy outlines

	tmpoutlines := t.outlines
	for key, outline := range tmpoutlines {
		if outline["p"] == page {
						outlines = append(outlines, map[string]interface{}{
							"t": outline["t"],
							"l": outline["l"],
							"x": outline["x"],
							"y": outline["y"],
							"p": t.page,
							"f": outline["f"],
							"s": outline["s"],
							"c": outline["c"],
						}...)
		}

	}

	// copy links

	tmplinks := t.links
	for key, link := range tmplinks {
		if link["p"] == page {
						links = append(links, map[string]interface{}{
							"p": t.page,
							"y": link["y"],
							"f": link["f"],
						}...)
		}

	}

	// return to last page

	t.LastPage(true)
	return true
}

func (t *TCPDF) AddTOC(page float64, numbersfont string, filler string, toc_name string, style string, color interface{}) {
		var nr string
	var sfill string
	var txt string
	var indent float64
	var outline float64
	var na string
	var pnalias interface{}
	var a string
	var n float64
	var numfills float64
	var p float64
	var fw float64
	var pagenum float64
	var np float64
	var alignnum string
	var aligntext string
	var gap string
	var i float64
	var nu interface{}
	var temppage interface{}
	var rowfill string
	var link interface{}
	var wfiller interface{}
	var tw float64
	page = null
	numbersfont = ""
	filler = "."
	toc_name = "TOC"
	style = ""
	color = []float64{0,0,0}
	fontsize := t.fontSizePt
	fontfamily := t.fontFamily
	fontstyle := t.fontStyle
	w := t.w - t.lMargin - t.rMargin
	spacer := t.GetStringWidth(Chr(32)) * 4
	lmargin := t.lMargin
	rmargin := t.rMargin
	x_start := t.GetX()
	page_first := t.page
	current_page := t.page
	page_fill_start := false
	page_fill_end := false
	current_column := t.current_column
	if empty_string(numbersfont) {
				numbersfont = t.default_monospaced_font
	}

	if empty_string(filler) {
				filler = " "
	}

	if empty_string(page) {
				gap = " "
	} else {
				gap = ""
				if page < 1 {
								page = 1
				}
	}

	t.SetFont(numbersfont, fontstyle, fontsize)
	numwidth := t.GetStringWidth("00000")
	maxpage := 0
	// used for pages on attached documents

	for key, outline := range t.outlines {
		// check for extra pages (used for attachments)

		if t.page > page_first && outline["p"] >= t.numpages {
						outline["p"] += t.page - page_first
		}

		if t.rtl {
						aligntext = "R"
						alignnum = "L"
		} else {
						aligntext = "L"
						alignnum = "R"
		}

		if outline["l"] == 0 {
						t.SetFont(fontfamily, outline["s"] + "B", fontsize)
		} else {
						t.SetFont(fontfamily, outline["s"], fontsize - outline["l"])
		}

		t.SetTextColorArray(outline["c"])
		// check for page break

		t.checkPageBreak(2 * t.GetCellHeight(t.fontSize))
		// set margins and X position

		if t.page == current_page && t.current_column == current_column {
						t.lMargin = lmargin
						t.rMargin = rmargin
		} else {
						if t.current_column != current_column {
											if t.rtl {
																	x_start = t.w - t.columns[t.current_column]["x"]
											} else {
																	x_start = t.columns[t.current_column]["x"]
											}
						}
						lmargin = t.lMargin
						rmargin = t.rMargin
						current_page = t.page
						current_column = t.current_column
		}

		t.SetX(x_start)
		indent = spacer * outline["l"]
		if t.rtl {
						t.x -= indent
						t.rMargin = t.w - t.x
		} else {
						t.x += indent
						t.lMargin = t.x
		}

		link = t.AddLink()
		t.SetLink(link, outline["y"], outline["p"])
		// write the text

		if t.rtl {
						txt = " " + outline["t"]
		} else {
						txt = outline["t"] + " "
		}

		t.Write(0, txt, link, false, aligntext, false, 0, false, false, 0, numwidth, "")
		if t.rtl {
						tw = t.x - t.lMargin
		} else {
						tw = t.w - t.rMargin - t.x
		}

		t.SetFont(numbersfont, fontstyle, fontsize)
		if empty_string(page) {
						pagenum = outline["p"]
		} else {
						// placemark to be replaced with the correct number
						pagenum = "{#" + outline["p"] + "}"
						if t.IsUnicodeFont() {
											pagenum = "{" + pagenum + "}"
						}
						maxpage = max(maxpage, outline["p"])
		}

		fw = tw - t.GetStringWidth(pagenum + filler)
		wfiller = t.GetStringWidth(filler)
		if wfiller > 0 {
						numfills = floor(fw / wfiller)
		} else {
						numfills = 0
		}

		if numfills > 0 {
						rowfill = str_repeat(filler, numfills)
		} else {
						rowfill = ""
		}

		if t.rtl {
						pagenum = pagenum + gap + rowfill
		} else {
						pagenum = rowfill + gap + pagenum
		}

		// write the number

		t.Cell(tw, 0, pagenum, 0, 1, alignnum, 0, link, 0)
	}

	page_last := t.GetPage()
	numpages := page_last - page_first + 1
	// account for booklet mode

	if t.booklet {
				// check if a blank page is required before TOC
				page_fill_start = page_first % 2 == 0 != page % 2 == 0
				page_fill_end = !numpages % 2 == 0 != page_fill_start
				if page_fill_start {
								// add a page at the end (to be moved before TOC)
								t.()
								page_last++
								numpages++
				}
				if page_fill_end {
								// add a page at the end
								t.()
								page_last++
								numpages++
				}
	}

	maxpage = max(maxpage, page_last)
	if !empty_string(page) {
				for p = page_first;p <= page_last;p++ {
					// get page data
					temppage = t.getPageBuffer(p)
					for n = 1;n <= maxpage;n++ {
						// update page numbers
						a = "{#" + n + "}"
						// get page number aliases
						pnalias = t.getInternalPageNumberAliases(a)
						// calculate replacement number
						if n >= page && n <= t.numpages {
												np = n + numpages
						} else {
												np = n
						}
						na = formatTOCPageNumber(t.starting_page_number + np - 1)
						nu = UTF8ToUTF16BE(na, false, t.isunicode, t.currentFont)
						// replace aliases with numbers
						for _, u := range pnalias["u"] {
							sfill = str_repeat(filler, max(0, len(u) - len(nu + " ")))
							if t.rtl {
														nr = nu + UTF8ToUTF16BE(" " + sfill, false, t.isunicode, t.currentFont)
							} else {
														nr = UTF8ToUTF16BE(sfill + " ", false, t.isunicode, t.currentFont) + nu
							}
							temppage = strings.ReplaceAll(temppage, u, nr)
						}
						for _, a := range pnalias["a"] {
							sfill = str_repeat(filler, max(0, len(a) - len(na + " ")))
							if t.rtl {
														nr = na + " " + sfill
							} else {
														nr = sfill + " " + na
							}
							temppage = strings.ReplaceAll(temppage, a, nr)
						}
					}
					// save changes
					t.setPageBuffer(p, temppage)
				}
				// move pages
				t.Bookmark(toc_name, 0, 0, page_first, style, color)
				if page_fill_start {
								t.MovePage(page_last, page_first)
				}
				for i = 0;i < numpages;i++ {
					t.MovePage(page_last, page)
				}
	}

}

func (t *TCPDF) AddHTMLTOC(page float64, toc_name string, templates interface{}, correct_align bool, style string, color interface{}) {
		var nr string
	var np float64
	var pnalias interface{}
	var sfill string
	var nu interface{}
	var na string
	var a string
	var n float64
	var temppage interface{}
	var i float64
	var p interface{}
	var pagenum string
	var row string
	var dom interface{}
	page = null
	toc_name = "TOC"
	templates = []any{}
	correct_align = true
	style = ""
	color = []float64{0,0,0}
	filler := " "
	prev_htmlLinkColorArray := t.htmlLinkColorArray
	prev_htmlLinkFontStyle := t.htmlLinkFontStyle
	// set new style for link

	t.htmlLinkColorArray = []interface{}{
	}
	t.htmlLinkFontStyle = ""
	page_first := t.GetPage()
	page_fill_start := false
	page_fill_end := false
	// get the font type used for numbers in each template

	current_font := t.fontFamily
	for level, html := range templates {
		dom = t.getHtmlDomArray(html)
		for key, value := range dom {
			if value["value"] == "#TOC_PAGE_NUMBER#" {
								t.SetFont(dom[key - 1]["fontname"])
								templates["F" + level] = t.IsUnicodeFont()
			}

		}

	}

	t.SetFont(current_font)
	maxpage := 0
	// used for pages on attached documents

	for key, outline := range t.outlines {
		// get HTML template

		row = templates[outline["l"]]
		if empty_string(page) {
						pagenum = outline["p"]
		} else {
						// placemark to be replaced with the correct number
						pagenum = "{#" + outline["p"] + "}"
						if templates["F" + outline["l"]] != nil && templates["F" + outline["l"]] {
											pagenum = "{" + pagenum + "}"
						}
						maxpage = max(maxpage, outline["p"])
		}

		// replace templates with current values

		row = strings.ReplaceAll(row, "#TOC_DESCRIPTION#", outline["t"])
		row = strings.ReplaceAll(row, "#TOC_PAGE_NUMBER#", pagenum)
		// add link to page

		row = "<a href="#" + outline["p"] + "," + outline["y"] + "">" + row + "</a>"
		// write bookmark entry

		t.WriteHTML(row, false, false, true, false, "")
	}

	// restore link styles

	t.htmlLinkColorArray = prev_htmlLinkColorArray
	t.htmlLinkFontStyle = prev_htmlLinkFontStyle
	// move TOC page and replace numbers

	page_last := t.GetPage()
	numpages := page_last - page_first + 1
	// account for booklet mode

	if t.booklet {
				// check if a blank page is required before TOC
				page_fill_start = page_first % 2 == 0 != page % 2 == 0
				page_fill_end = !numpages % 2 == 0 != page_fill_start
				if page_fill_start {
								// add a page at the end (to be moved before TOC)
								t.()
								page_last++
								numpages++
				}
				if page_fill_end {
								// add a page at the end
								t.()
								page_last++
								numpages++
				}
	}

	maxpage = max(maxpage, page_last)
	if !empty_string(page) {
				for p = page_first;p <= page_last;p++ {
					// get page data
					temppage = t.getPageBuffer(p)
					for n = 1;n <= maxpage;n++ {
						// update page numbers
						a = "{#" + n + "}"
						// get page number aliases
						pnalias = t.getInternalPageNumberAliases(a)
						// calculate replacement number
						if n >= page {
												np = n + numpages
						} else {
												np = n
						}
						na = formatTOCPageNumber(t.starting_page_number + np - 1)
						nu = UTF8ToUTF16BE(na, false, t.isunicode, t.currentFont)
						// replace aliases with numbers
						for _, u := range pnalias["u"] {
							if correct_align {
														sfill = str_repeat(filler, len(u) - len(nu + " "))
														if t.rtl {
																						nr = nu + UTF8ToUTF16BE(" " + sfill, false, t.isunicode, t.currentFont)
														} else {
																						nr = UTF8ToUTF16BE(sfill + " ", false, t.isunicode, t.currentFont) + nu
														}
							} else {
														nr = nu
							}
							temppage = strings.ReplaceAll(temppage, u, nr)
						}
						for _, a := range pnalias["a"] {
							if correct_align {
														sfill = str_repeat(filler, len(a) - len(na + " "))
														if t.rtl {
																						nr = na + " " + sfill
														} else {
																						nr = sfill + " " + na
														}
							} else {
														nr = na
							}
							temppage = strings.ReplaceAll(temppage, a, nr)
						}
					}
					// save changes
					t.setPageBuffer(p, temppage)
				}
				// move pages
				t.Bookmark(toc_name, 0, 0, page_first, style, color)
				if page_fill_start {
								t.MovePage(page_last, page_first)
				}
				for i = 0;i < numpages;i++ {
					t.MovePage(page_last, page)
				}
	}

}

func (t *TCPDF) StartTransaction() {
		if t.objcopy != nil {
				// remove previous copy
				t.CommitTransaction()
	}

	// record current page number and Y position

	t.start_transaction_page = t.page
	t.start_transaction_y = t.y
	// clone current object

	t.objcopy = objclone(this)
}

func (t *TCPDF) CommitTransaction() {
		if t.objcopy != nil {
				t.objcopy -> _destroy(true, true)
				// The unique file_id should not be used during cleanup again
				t.objcopy -> file_id = NULL
				t.objcopy = nil
	}

}

func (t *TCPDF) RollbackTransaction(self bool) TCPDF {
		var objvars interface{}
	self = false
	if !t.objcopy != nil {
				return this
	}

	file_id := t.file_id
	objcopy := t.objcopy
	t._destroy(true, true)
	if self {
				objvars = get_object_vars(objcopy)
				for key, value := range objvars {
					t. = value
				}
				objcopy true true
				objcopy = nil
				return this
	}

	t.file_id = file_id
	return objcopy
}

func (t *TCPDF) SetEqualColumns(numcols float64, width float64, y float64) {
		var i float64
	var space float64
	var maxwidth float64
	numcols = 0
	width = 0
	y = null
	t.columns = []interface{}{
	}
	if numcols < 2 {
				numcols = 0
				t.columns = []interface{}{
				}
	} else {
				// maximum column width
				maxwidth = t.w - t.original_lMargin - t.original_rMargin / numcols
				if width == 0 || width > maxwidth {
								width = maxwidth
				}
				if empty_string(y) {
								y = t.y
				}
				// space between columns
				space = t.w - t.original_lMargin - t.original_rMargin - numcols * width / numcols - 1
				// fill the columns array (with, space, starting Y position)
				for i = 0;i < numcols;i++ {
					t.columns[i] = map[string]interface{}{
						"w": width,
						"s": space,
						"y": y,
					}
				}
	}

	t.num_columns = numcols
	t.current_column = 0
	t.column_start_page = t.page
	t.SelectColumn(0)
}

func (t *TCPDF) ResetColumns() {
		t.lMargin = t.original_lMargin
	t.rMargin = t.original_rMargin
	t.SetEqualColumns()
}

func (t *TCPDF) SetColumnsArray(columns interface{}) {
		t.columns = columns
	t.num_columns = len(columns)
	t.current_column = 0
	t.column_start_page = t.page
	t.SelectColumn(0)
}

func (t *TCPDF) SelectColumn(col float64) {
		var x float64
	var i float64
	var colpos float64
	var listindent float64
	col = null
	if empty_string(col) {
				col = t.current_column
	} else if col >= t.num_columns {
				col = 0
	}

	xshift := map[string]interface{}{
		"x": 0,
		"s": map[string]float64{
			"H": 0,
			"V": 0,
		},
		"p": map[string]float64{
			"L": 0,
			"T": 0,
			"R": 0,
			"B": 0,
		},
	}
	enable_thead := false
	if t.num_columns > 1 {
				if col != t.current_column {
								// move Y pointer at the top of the column
								if t.column_start_page == t.page {
													t.y = t.columns[col]["y"]
								} else {
													t.y = t.tMargin
								}
								// Avoid to write table headers more than once
								if t.page > t.maxselcol["page"] || t.page == t.maxselcol["page"] && col > t.maxselcol["column"] {
													enable_thead = true
													t.maxselcol["page"] = t.page
													t.maxselcol["column"] = col
								}
				}
				xshift = t.colxshift
				// set X position of the current column by case
				listindent = t.listindentlevel * t.listindent
				// calculate column X position
				colpos = 0
				for i = 0;i < col;i++ {
					colpos += t.columns[i]["w"] + t.columns[i]["s"]
				}
				if t.rtl {
								x = t.w - t.original_rMargin - colpos
								t.rMargin = t.w - x + listindent
								t.lMargin = x - t.columns[col]["w"]
								t.x = x - listindent
				} else {
								x = t.original_lMargin + colpos
								t.lMargin = x + listindent
								t.rMargin = t.w - x - t.columns[col]["w"]
								t.x = x + listindent
				}
				t.columns[col]["x"] = x
	}

	t.current_column = col
	// fix for HTML mode

	t.newline = true
	// print HTML table header (if any)

	if !empty_string(t.thead) && !t.inthead {
				if enable_thead {
								// print table header
								t.WriteHTML(t.thead, false, false, false, false, "")
								t.y += xshift["s"]["V"]
								// store end of header position
								if !t.columns[col]["th"] != nil {
													t.columns[col]["th"] = []interface{}{
													}
								}
								t.columns[col]["th"]["\'" + t.page + "\'"] = t.y
								t.lasth = 0
				} else if t.columns[col]["th"]["\'" + t.page + "\'"] != nil {
								t.y = t.columns[col]["th"]["\'" + t.page + "\'"]
				}
	}

	// account for an html table cell over multiple columns

	if t.rtl {
				t.rMargin += xshift["x"]
				t.x -= xshift["x"] + xshift["p"]["R"]
	} else {
				t.lMargin += xshift["x"]
				t.x += xshift["x"] + xshift["p"]["L"]
	}

}

func (t *TCPDF) GetColumn() float64 {
		return t.current_column
}

func (t *TCPDF) GetNumberOfColumns() float64 {
		return t.num_columns
}

func (t *TCPDF) SetTextRenderingMode(stroke float64, fill bool, clip bool) {
		var textstrokewidth float64
	var textrendermode float64
	stroke = 0
	fill = true
	clip = false
	// Ref.: PDF 32000-1:2008 - 9.3.6 Text Rendering Mode

	// convert text rendering parameters

	if stroke < 0 || !is_numeric(stroke) {
				stroke = 0
	}

	if fill == true {
				if stroke > 0 {
								if clip == true {
													// Fill, then stroke text and add to path for clipping
													textrendermode = 6
								} else {
													// Fill, then stroke text
													textrendermode = 2
								}
								textstrokewidth = stroke
				} else {
								if clip == true {
													// Fill text and add to path for clipping
													textrendermode = 4
								} else {
													// Fill text
													textrendermode = 0
								}
				}
	} else {
				if stroke > 0 {
								if clip == true {
													// Stroke text and add to path for clipping
													textrendermode = 5
								} else {
													// Stroke text
													textrendermode = 1
								}
								textstrokewidth = stroke
				} else {
								if clip == true {
													// Add text to path for clipping
													textrendermode = 7
								} else {
													// Neither fill nor stroke text (invisible)
													textrendermode = 3
								}
				}
	}

	t.textrendermode = textrendermode
	t.textstrokewidth = stroke
}

func (t *TCPDF) SetTextShadow(params interface{}) {
		params = map[string]interface{}{"enabled":false,"depth_w":0,"depth_h":0,"color":false,"opacity":1,"blend_mode":"Normal"}
	if params["enabled"] != nil {
				t.txtshadow["enabled"] = ternary(params["enabled"],true,false)
	} else {
				t.txtshadow["enabled"] = false
	}

	if params["depth_w"] != nil {
				t.txtshadow["depth_w"] = FloatVal(params["depth_w"])
	} else {
				t.txtshadow["depth_w"] = 0
	}

	if params["depth_h"] != nil {
				t.txtshadow["depth_h"] = FloatVal(params["depth_h"])
	} else {
				t.txtshadow["depth_h"] = 0
	}

	if params["color"] != nil && params["color"] != false && IsArray(params["color"]) {
				t.txtshadow["color"] = params["color"]
	} else {
				t.txtshadow["color"] = t.strokecolor
	}

	if params["opacity"] != nil {
				t.txtshadow["opacity"] = min(1, max(0, FloatVal(params["opacity"])))
	} else {
				t.txtshadow["opacity"] = 1
	}

	if params["blend_mode"] != nil && slices.Contains([]string{
		"Normal",
		"Multiply",
		"Screen",
		"Overlay",
		"Darken",
		"Lighten",
		"ColorDodge",
		"ColorBurn",
		"HardLight",
		"SoftLight",
		"Difference",
		"Exclusion",
		"Hue",
		"Saturation",
		"Color",
		"Luminosity",
	}, params["blend_mode"]) {
				t.txtshadow["blend_mode"] = params["blend_mode"]
	} else {
				t.txtshadow["blend_mode"] = "Normal"
	}

	if t.txtshadow["depth_w"] == 0 && t.txtshadow["depth_h"] == 0 || t.txtshadow["opacity"] == 0 {
				t.txtshadow["enabled"] = false
	}

}

func (t *TCPDF) GetTextShadow() interface{} {
		return t.txtshadow
}

func (t *TCPDF) hyphenateWord(word interface{}, patterns interface{}, dictionary interface{}, leftmin float64, rightmin float64, charmin float64, charmax float64) interface{} {
		var level string
	var zero float64
	var j float64
	var digits float64
	var pattern_length interface{}
	var subword interface{}
	var i float64
	var imax interface{}
	dictionary = []any{}
	leftmin = 1
	rightmin = 2
	charmin = 1
	charmax = 8
	hyphenword := []interface{}{
	}
	// hyphens positions

	numchars := len(word)
	if numchars <= charmin {
				return word
	}

	word_string := UTF8ArrSubString(word, "", "", t.isunicode)
	// some words will be returned as-is

	pattern := "/^([a-zA-Z0-9_\.\-]+)@((\[[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.)|(([a-zA-Z0-9\-]+\.)+))([a-zA-Z]{2,4}|[0-9]{1,3})(\]?)$/"
	if PregMatch(&ParamsPregMatch{Pattern: pattern, Input: word_string}) > 0 {
				// email
				return word
	}

	pattern = "/(([a-zA-Z0-9\-]+\.)?)((\[[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.)|(([a-zA-Z0-9\-]+\.)+))([a-zA-Z]{2,4}|[0-9]{1,3})(\]?)$/"
	if PregMatch(&ParamsPregMatch{Pattern: pattern, Input: word_string}) > 0 {
				// URL
				return word
	}

	if dictionary[word_string] != nil {
				return UTF8StringToArray(dictionary[word_string], t.isunicode, t.currentFont)
	}

	// surround word with '_' characters

	tmpword := append([]float64{
		46,
	}, word...)
	tmpnumchars := numchars + 2
	maxpos := tmpnumchars - 1
	for pos := 0;pos < maxpos;pos++ {
		imax = min(tmpnumchars - pos, charmax)
		for i = 1;i <= imax;i++ {
			subword = strings.ToLower(UTF8ArrSubString(tmpword, pos, pos + i, t.isunicode))
			if patterns[subword] != nil {
								pattern = UTF8StringToArray(patterns[subword], t.isunicode, t.currentFont)
								pattern_length = len(pattern)
								digits = 1
								for j = 0;j < pattern_length;j++ {
									// check if $pattern[$j] is a number = hyphenation level (only numbers from 1 to 5 are valid)
									if pattern[j] >= 48 && pattern[j] <= 57 {
																if j == 0 {
																								zero = pos - 1
																} else {
																								zero = pos + j - digits
																}
																// get hyphenation level
																level = pattern[j] - 48
																// if two levels from two different patterns match at the same point, the higher one is selected.
																if !hyphenword[zero] != nil || hyphenword[zero] < level {
																								hyphenword[zero] = level
																}
																digits++
									}
								}
			}

		}
	}
	inserted := 0
	maxpos = numchars - rightmin
	for i = leftmin;i <= maxpos;i++ {
		// only odd levels indicate allowed hyphenation points

		if hyphenword[i] != nil && hyphenword[i] % 2 != 0 {
						// 173 = soft hyphen character
						array_splice(word, i + inserted, 0, 173)
						inserted++
		}

	}
	return word
}

func (t *TCPDF) HyphenateText(text string, patterns interface{}, dictionary interface{}, leftmin float64, rightmin float64, charmin float64, charmax float64) string {
		var compare interface{}
	var current interface{}
	var expected []float64
	dictionary = []any{}
	leftmin = 1
	rightmin = 2
	charmin = 1
	charmax = 8
	text = t.Unhtmlentities(text)
	word := []interface{}{
	}
	// last word

	txtarr := []interface{}{
	}
	// text to be returned

	intag := false
	// true if we are inside an HTML tag

	skip := false
	// true to skip hyphenation

	if !IsArray(patterns) {
				patterns = getHyphenPatternsFromTEX(patterns)
	}

	// get array of characters

	unichars := UTF8StringToArray(text, t.isunicode, t.currentFont)
	// for each char

	for _, char := range unichars {
		if !intag && !skip && uni_type[char] == "L" {
						// letter character
						word = append(word, char...)
		} else {
						// other type of character
						if !empty_string(word) {
											// hypenate the word
											txtarr = append(txtarr, t.hyphenateWord(word, patterns, dictionary, leftmin, rightmin, charmin, charmax)...)
											word = []interface{}{
											}
						}
						txtarr = append(txtarr, char...)
						if Chr(char) == "<" {
											// we are inside an HTML tag
											intag = true
						} else if intag && Chr(char) == ">" {
											// end of HTML tag
											intag = false
											// check for style tag
											expected = []float64{
												115,
												116,
												121,
												108,
												101,
											}
											// = 'style'
											current = txtarr[-6:5]
											// last 5 chars
											compare = array_diff(expected, current)
											if Empty(compare) {
																	// check if it is a closing tag
																	expected = []float64{
																		47,
																	}
																	// = '/'
																	current = txtarr[-7:1]
																	compare = array_diff(expected, current)
																	if Empty(compare) {
																								// closing style tag
																								skip = false
																	} else {
																								// opening style tag
																								skip = true
																	}
											}
						}
		}

	}

	if !empty_string(word) {
				// hypenate the word
				txtarr = append(txtarr, t.hyphenateWord(word, patterns, dictionary, leftmin, rightmin, charmin, charmax)...)
	}

	// convert char array to string and return

	return UTF8ArrSubString(txtarr, "", "", t.isunicode)
}

func (t *TCPDF) SetRasterizeVectorImages(mode bool) {
		t.rasterize_vector_images = mode
}

func (t *TCPDF) SetFontSubsetting(enable bool) {
		enable = true
	if t.pdfa_mode {
				t.font_subsetting = false
	} else {
				t.font_subsetting = ternary(enable,true,false)
	}

}

func (t *TCPDF) GetFontSubsetting() bool {
		return t.font_subsetting
}

func (t *TCPDF) StringLeftTrim(str string, replace string) string {
		replace = ""
	return preg_replace("/^" + t.re_space["p"] + "+/" + t.re_space["m"], replace, str)
}

func (t *TCPDF) StringRightTrim(str string, replace string) string {
		replace = ""
	return preg_replace("/" + t.re_space["p"] + "+$/" + t.re_space["m"], replace, str)
}

func (t *TCPDF) StringTrim(str string, replace string) string {
		replace = ""
	str = t.StringLeftTrim(str, replace)
	str = t.StringRightTrim(str, replace)
	return str
}

func (t *TCPDF) IsUnicodeFont() bool {
		return t.currentFont["type"] == "TrueTypeUnicode" || t.currentFont["type"] == "cidfont0"
}

func (t *TCPDF) GetFontFamilyName(fontfamily string) string {
		var pattern 
	var font interface{}
	var replacement 
	// remove spaces and symbols

	fontfamily = preg_replace("/[^a-z0-9_\,]/", "", strings.ToLower(fontfamily))
	// extract all font names

	fontslist := Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[,]/"), input: fontfamily.(string)})
	// find first valid font name

	for _, font := range fontslist {
		// replace font variations

		font = preg_replace("/regular$/", "", font)
		font = preg_replace("/italic$/", "I", font)
		font = preg_replace("/oblique$/", "I", font)
		font = preg_replace("/bold([I]?)$/", "B\\1", font)
		// replace common family names and core fonts

		pattern = []interface{}{
		}
		replacement = []interface{}{
		}
		pattern = append(pattern, "/^serif|^cursive|^fantasy|^timesnewroman/"...)
		replacement = append(replacement, "times"...)
		pattern = append(pattern, "/^sansserif/"...)
		replacement = append(replacement, "helvetica"...)
		pattern = append(pattern, "/^monospace/"...)
		replacement = append(replacement, "courier"...)
		font = preg_replace(pattern, replacement, font)
		if slices.Contains(t.fontlist, strings.ToLower(font)) || slices.Contains(t.fontkeys, font) {
						return font
		}

	}

	// return current font as default

	return t.currentFont["fontkey"]
}

func (t *TCPDF) StartTemplate(w float64, h float64, group interface{}) interface{} {
		w = 0
	h = 0
	group = false
	if t.inxobj {
				// we are already inside an XObject template
				return false
	}

	t.inxobj = true
	t.n++
	// XObject ID

	t.xobjid = "XT" + t.n
	// object ID

	t.xobjects[t.xobjid] = map[string]float64{
		"n": t.n,
	}
	// store current graphic state

	t.xobjects[t.xobjid]["gvars"] = t.getGraphicVars()
	// initialize data

	t.xobjects[t.xobjid]["intmrk"] = 0
	t.xobjects[t.xobjid]["transfmrk"] = []interface{}{
	}
	t.xobjects[t.xobjid]["outdata"] = ""
	t.xobjects[t.xobjid]["xobjects"] = []interface{}{
	}
	t.xobjects[t.xobjid]["images"] = []interface{}{
	}
	t.xobjects[t.xobjid]["fonts"] = []interface{}{
	}
	t.xobjects[t.xobjid]["annotations"] = []interface{}{
	}
	t.xobjects[t.xobjid]["extgstates"] = []interface{}{
	}
	t.xobjects[t.xobjid]["gradients"] = []interface{}{
	}
	t.xobjects[t.xobjid]["spot_colors"] = []interface{}{
	}
	// set new environment

	t.num_columns = 1
	t.current_column = 0
	t.SetAutoPageBreak(false)
	if w == "" || w <= 0 {
				w = t.w - t.lMargin - t.rMargin
	}

	if h == "" || h <= 0 {
				h = t.h - t.tMargin - t.bMargin
	}

	t.xobjects[t.xobjid]["x"] = 0
	t.xobjects[t.xobjid]["y"] = 0
	t.xobjects[t.xobjid]["w"] = w
	t.xobjects[t.xobjid]["h"] = h
	t.w = w
	t.h = h
	t.wPt = t.w * t.k
	t.hPt = t.h * t.k
	t.fwPt = t.wPt
	t.fhPt = t.hPt
	t.x = 0
	t.y = 0
	t.lMargin = 0
	t.rMargin = 0
	t.tMargin = 0
	t.bMargin = 0
	// set group mode

	t.xobjects[t.xobjid]["group"] = group
	return t.xobjid
}

func (t *TCPDF) EndTemplate() interface{} {
		if !t.inxobj {
				// we are not inside a template
				return false
	}

	t.inxobj = false
	// restore previous graphic state

	t.setGraphicVars(t.xobjects[t.xobjid]["gvars"], true)
	return t.xobjid
}

func (t *TCPDF) PrintTemplate(id string, x float64, y float64, w float64, h float64, align string, palign string, fitonpage bool) {
		var ay float64
	var ax float64
	var coordlt float64
	var rb_x float64
	var xt float64
	var ah float64
	var aw float64
	var coordrb float64
	x = null
	y = null
	w = 0
	h = 0
	align = ""
	palign = ""
	fitonpage = false
	if t.state != 2 {
				return
	}

	if !t.xobjects[id] != nil {
				t.Error("The XObject Template \'" + id + "\' doesn\'t exist!")
	}

	if t.inxobj {
				if id == t.xobjid {
								// close current template
								t.EndTemplate()
				} else {
								// use the template as resource for the template currently opened
								t.xobjects[t.xobjid]["xobjects"][id] = t.xobjects[id]
				}
	}

	// set default values

	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	ow := t.xobjects[id]["w"]
	if ow <= 0 {
				ow = 1
	}

	oh := t.xobjects[id]["h"]
	if oh <= 0 {
				oh = 1
	}

	// calculate template width and height on document

	if w <= 0 && h <= 0 {
				w = ow
				h = oh
	} else if w <= 0 {
				w = h * ow / oh
	} else if h <= 0 {
				h = w * oh / ow
	}

	// fit the template on available space

	list(w, h, x, y) = t.fitBlock(w, h, x, y, fitonpage)
	// set page alignment

	rb_y := y + h
	// set alignment

	if t.rtl {
				if palign == "L" {
								xt = t.lMargin
				} else if palign == "C" {
								xt = t.w + t.lMargin - t.rMargin - w / 2
				} else if palign == "R" {
								xt = t.w - t.rMargin - w
				} else {
								xt = x - w
				}
				rb_x = xt
	} else {
				if palign == "L" {
								xt = t.lMargin
				} else if palign == "C" {
								xt = t.w + t.lMargin - t.rMargin - w / 2
				} else if palign == "R" {
								xt = t.w - t.rMargin - w
				} else {
								xt = x
				}
				rb_x = xt + w
	}

	// print XObject Template + Transformation matrix

	t.StartTransform()
	// translate and scale

	sx := w / ow
	sy := h / oh
	tm := []interface{}{
	}
	tm[0] = sx
	tm[1] = 0
	tm[2] = 0
	tm[3] = sy
	tm[4] = xt * t.k
	tm[5] = t.h - h - y * t.k
	t.transform(tm)
	// set object

	t._out("/" + id + " Do")
	t.StopTransform()
	// add annotations

	if !Empty(t.xobjects[id]["annotations"]) {
				for _, annot := range t.xobjects[id]["annotations"] {
					// transform original coordinates
					coordlt = getTransformationMatrixProduct(tm, []float64{
						1,
						0,
						0,
						1,
						annot["x"] * t.k,
						-annot["y"] * t.k,
					})
					ax = coordlt[4] / t.k
					ay = t.h - h - coordlt[5] / t.k
					coordrb = getTransformationMatrixProduct(tm, []float64{
						1,
						0,
						0,
						1,
						annot["x"] + annot["w"] * t.k,
						-annot["y"] - annot["h"] * t.k,
					})
					aw = coordrb[4] / t.k - ax
					ah = t.h - h - coordrb[5] / t.k - ay
					t.Annotation(ax, ay, aw, ah, annot["text"], annot["opt"], annot["spaces"])
				}
	}

	// set pointer to align the next text/objects

	switch align {
	case "T":
		{
		t.y = y
		t.x = rb_x
		break
		}
	case "M":
		{
		t.y = y + round(h / 2)
		t.x = rb_x
		break
		}
	case "B":
		{
		t.y = rb_y
		t.x = rb_x
		break
		}
	case "N":
		{
		t.SetY(rb_y)
		break
		}
	default:
	}

}

func (t *TCPDF) SetFontStretching(perc float64) {
		perc = 100
	t.font_stretching = perc
}

func (t *TCPDF) GetFontStretching() float64 {
		return t.font_stretching
}

func (t *TCPDF) SetFontSpacing(spacing float64) {
		spacing = 0
	t.font_spacing = spacing
}

func (t *TCPDF) GetFontSpacing() float64 {
		return t.font_spacing
}

func (t *TCPDF) GetPageRegions() interface{} {
		return t.page_regions
}

func (t *TCPDF) SetPageRegions(regions interface{}) {
		regions = []any{}
	// empty current regions array

	t.page_regions = []interface{}{
	}
	// add regions

	for _, data := range regions {
		t.AddPageRegion(data)
	}

}

func (t *TCPDF) AddPageRegion(region interface{}) {
		if !region["page"] != nil || Empty(region["page"]) {
				region["page"] = t.page
	}

	if region["xt"] != nil && region["xb"] != nil && region["xt"] > 0 && region["xb"] > 0 && region["yt"] != nil && region["yb"] != nil && region["yt"] >= 0 && region["yt"] < region["yb"] && region["side"] != nil && region["side"] == "L" || region["side"] == "R" {
				page_regions = append(page_regions, region...)
	}

}

func (t *TCPDF) RemovePageRegion(key float64) {
		if t.page_regions[key] != nil {
				delete(t.page_regions, key)
	}

}

func (t *TCPDF) checkPageRegions(h float64, x float64, y float64) []float64 {
		var new_margin interface{}
	var xb interface{}
	var xt interface{}
	var yb interface{}
	var yt interface{}
	var minv interface{}
	// set default values

	if x == "" {
				x = t.x
	}

	if y == "" {
				y = t.y
	}

	if !t.check_page_regions || Empty(t.page_regions) {
				// no page regions defined
				return []float64{
					x,
					y,
				}
	}

	if Empty(h) {
				h = t.GetCellHeight(t.fontSize)
	}

	// check for page break

	if t.checkPageBreak(h, y) {
				// the content will be printed on a new page
				x = t.x
				y = t.y
	}

	if t.num_columns > 1 {
				if t.rtl {
								t.lMargin = t.columns[t.current_column]["x"] - t.columns[t.current_column]["w"]
				} else {
								t.rMargin = t.w - t.columns[t.current_column]["x"] - t.columns[t.current_column]["w"]
				}
	} else {
				if t.rtl {
								t.lMargin = max(t.clMargin, t.original_lMargin)
				} else {
								t.rMargin = max(t.crMargin, t.original_rMargin)
				}
	}

	// adjust coordinates and page margins

	for regid, regdata := range t.page_regions {
		if regdata["page"] == t.page {
						// check region boundaries
						if y > regdata["yt"] - h && y <= regdata["yb"] {
											// Y is inside the region
											minv = regdata["xb"] - regdata["xt"] / regdata["yb"] - regdata["yt"]
											// inverse of angular coefficient
											yt = max(y, regdata["yt"])
											yb = min(yt + h, regdata["yb"])
											xt = yt - regdata["yt"] * minv + regdata["xt"]
											xb = yb - regdata["yt"] * minv + regdata["xt"]
											if regdata["side"] == "L" {
																	// left side
																	new_margin = max(xt, xb)
																	if t.lMargin < new_margin {
																								if t.rtl {
																																// adjust left page margin
																																t.lMargin = max(0, new_margin)
																								}
																								if x < new_margin {
																																// adjust x position
																																x = new_margin
																																if new_margin > t.w - t.rMargin {
																																									// adjust y position
																																									y = regdata["yb"] - h
																																}
																								}
																	}
											} else if regdata["side"] == "R" {
																	// right side
																	new_margin = min(xt, xb)
																	if t.w - t.rMargin > new_margin {
																								if !t.rtl {
																																// adjust right page margin
																																t.rMargin = max(0, t.w - new_margin)
																								}
																								if x > new_margin {
																																// adjust x position
																																x = new_margin
																																if new_margin > t.lMargin {
																																									// adjust y position
																																									y = regdata["yb"] - h
																																}
																								}
																	}
											}
						}
		}

	}

	return []float64{
		x,
		y,
	}
}

func (t *TCPDF) ImageSVG(file string, x float64, y float64, w float64, h float64, link interface{}, align string, palign string, border interface{}, fitonpage bool) {
		var svgscale_old_x float64
	var ximg float64
	var aspect_ratio interface{}
	var view_box 
	var tmp 
	var bx float64
	var svgscale_old_y float64
	var by float64
	var error_message interface{}
	var regs *[]interface{}
	var svgdata interface{}
	x = null
	y = null
	w = 0
	h = 0
	link = ""
	align = ""
	palign = ""
	border = 0
	fitonpage = false
	if t.state != 2 {
				return
	}

	// reset SVG vars

	t.svggradients = []interface{}{
	}
	t.svggradientid = 0
	t.svgdefsmode = false
	t.svgdefs = []interface{}{
	}
	t.svgclipmode = false
	t.svgclippaths = []interface{}{
	}
	t.svgcliptm = []interface{}{
	}
	t.svgclipid = 0
	t.svgtext = ""
	t.svgtextmode = []interface{}{
	}
	if t.rasterize_vector_images && w > 0 && h > 0 {
				// convert SVG to raster image using GD or ImageMagick libraries
				return t.Image(file, x, y, w, h, "SVG", link, align, true, 300, palign, false, false, border, false, false, false)
	}

	if file[0] == "@" {
				// image from string
				t.svgdir = ""
				svgdata = Substr(&ParamsSubstr{s: file, start: 1})
	} else {
				// SVG file
				t.svgdir = dirname(file)
				svgdata = t.getCachedFileContents(file)
	}

	if svgdata == FALSE {
				t.Error("SVG file not found: " + file)
	}

	if empty_string(x) {
				x = t.x
	}

	if empty_string(y) {
				y = t.y
	}

	// check page for no-write regions and adapt page margins if necessary

	list(x, y) = t.checkPageRegions(h, x, y)
	k := t.k
	ox := 0
	oy := 0
	ow := w
	oh := h
	aspect_ratio_align := "xMidYMid"
	aspect_ratio_ms := "meet"
	regs := []interface{}{
	}
	// get original image width and height

	PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)<svg([^\>]*)>`, Input: svgdata, Matches: &regs})
	if regs[1] != nil && !Empty(regs[1]) {
				tmp = []interface{}{
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+x[\s]*=[\s]*"([^"]*)"`, Input: regs[1], Matches: &tmp})== 1 {
								ox = t.GetHTMLUnitToUnits(tmp[1], 0, t.svgunit, false)
				}
				tmp = []interface{}{
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+y[\s]*=[\s]*"([^"]*)"`, Input: regs[1], Matches: &tmp})== 1 {
								oy = t.GetHTMLUnitToUnits(tmp[1], 0, t.svgunit, false)
				}
				tmp = []interface{}{
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+width[\s]*=[\s]*"([^"]*)"`, Input: regs[1], Matches: &tmp})== 1 {
								ow = t.GetHTMLUnitToUnits(tmp[1], 1, t.svgunit, false)
				}
				tmp = []interface{}{
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+height[\s]*=[\s]*"([^"]*)"`, Input: regs[1], Matches: &tmp})== 1 {
								oh = t.GetHTMLUnitToUnits(tmp[1], 1, t.svgunit, false)
				}
				tmp = []interface{}{
				}
				view_box = []interface{}{
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+viewBox[\s]*=[\s]*"[\s]*([0-9\.\-]+)[\s]+([0-9\.\-]+)[\s]+([0-9\.]+)[\s]+([0-9\.]+)[\s]*"`, Input: regs[1], Matches: &tmp})== 1 {
								if len(tmp) == 5 {
													array_shift(tmp)
													for key, val := range tmp {
														view_box[key] = t.GetHTMLUnitToUnits(val, 0, t.svgunit, false)
													}
													ox = view_box[0]
													oy = view_box[1]
								}
								// get aspect ratio
								tmp = []interface{}{
								}
								if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[\s]+preserveAspectRatio[\s]*=[\s]*"([^"]*)"`, Input: regs[1], Matches: &tmp})== 1 {
													aspect_ratio = Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\s]+/si"), input: tmp[1].(string)})
													switch len(aspect_ratio) {
													case 3:
														{
														aspect_ratio_align = aspect_ratio[1]
														aspect_ratio_ms = aspect_ratio[2]
														break
														}
													case 2:
														{
														aspect_ratio_align = aspect_ratio[0]
														aspect_ratio_ms = aspect_ratio[1]
														break
														}
													case 1:
														{
														aspect_ratio_align = aspect_ratio[0]
														aspect_ratio_ms = "meet"
														break
														}
													}
								}
				}
	}

	if ow <= 0 {
				ow = 1
	}

	if oh <= 0 {
				oh = 1
	}

	// calculate image width and height on document

	if w <= 0 && h <= 0 {
				// convert image size to document unit
				w = ow
				h = oh
	} else if w <= 0 {
				w = h * ow / oh
	} else if h <= 0 {
				h = w * oh / ow
	}

	// fit the image on available space

	list(w, h, x, y) = t.fitBlock(w, h, x, y, fitonpage)
	if t.rasterize_vector_images {
				// convert SVG to raster image using GD or ImageMagick libraries
				return t.Image(file, x, y, w, h, "SVG", link, align, true, 300, palign, false, false, border, false, false, false)
	}

	// set alignment

	t.img_rb_y = y + h
	// set alignment

	if t.rtl {
				if palign == "L" {
								ximg = t.lMargin
				} else if palign == "C" {
								ximg = t.w + t.lMargin - t.rMargin - w / 2
				} else if palign == "R" {
								ximg = t.w - t.rMargin - w
				} else {
								ximg = x - w
				}
				t.img_rb_x = ximg
	} else {
				if palign == "L" {
								ximg = t.lMargin
				} else if palign == "C" {
								ximg = t.w + t.lMargin - t.rMargin - w / 2
				} else if palign == "R" {
								ximg = t.w - t.rMargin - w
				} else {
								ximg = x
				}
				t.img_rb_x = ximg + w
	}

	// store current graphic vars

	gvars := t.getGraphicVars()
	// store SVG position and scale factors

	svgoffset_x := ximg - ox * t.k
	svgoffset_y := -y - oy * t.k
	if view_box[2] != nil && view_box[2] > 0 && view_box[3] > 0 {
				ow = view_box[2]
				oh = view_box[3]
	} else {
				if ow <= 0 {
								ow = w
				}
				if oh <= 0 {
								oh = h
				}
	}

	svgscale_x := w / ow
	svgscale_y := h / oh
	// scaling and alignment

	if aspect_ratio_align != "none" {
				// store current scaling values
				svgscale_old_x = svgscale_x
				svgscale_old_y = svgscale_y
				// force uniform scaling
				if aspect_ratio_ms == "slice" {
								// the entire viewport is covered by the viewBox
								if svgscale_x > svgscale_y {
													svgscale_y = svgscale_x
								} else if svgscale_x < svgscale_y {
													svgscale_x = svgscale_y
								}
				} else {
								// meet
								// the entire viewBox is visible within the viewport
								if svgscale_x < svgscale_y {
													svgscale_y = svgscale_x
								} else if svgscale_x > svgscale_y {
													svgscale_x = svgscale_y
								}
				}
				// correct X alignment
				switch Substr(&ParamsSubstr{s: aspect_ratio_align, start: 1, length: 3}) {
				case "Min":
					{
					// do nothing
					break
					}
				case "Max":
					{
					svgoffset_x += w * t.k - ow * t.k * svgscale_x
					break
					}
				default:
				case "Mid":
					{
					svgoffset_x += w * t.k - ow * t.k * svgscale_x / 2
					break
					}
				}
				// correct Y alignment
				switch Substr(&ParamsSubstr{s: aspect_ratio_align, start: 5}) {
				case "Min":
					{
					// do nothing
					break
					}
				case "Max":
					{
					svgoffset_y -= h * t.k - oh * t.k * svgscale_y
					break
					}
				default:
				case "Mid":
					{
					svgoffset_y -= h * t.k - oh * t.k * svgscale_y / 2
					break
					}
				}
	}

	// store current page break mode

	page_break_mode := t.autoPageBreak
	page_break_margin := t.GetBreakMargin()
	cell_padding := t.cell_padding
	t.SetCellPadding(0)
	t.SetAutoPageBreak(false)
	// save the current graphic state

	t._out("q" + t.epsmarker)
	// set initial clipping mask

	t.Rect(ximg, y, w, h, "CNZ", []interface{}{
	}, []interface{}{
	})
	// scale and translate

	e := ox * t.k * 1 - svgscale_x
	f := t.h - oy * t.k * 1 - svgscale_y
	t._out(fmt.Sprintf("%f %f %f %f %f %f cm", svgscale_x, 0, 0, svgscale_y, e + svgoffset_x, f + svgoffset_y))
	// creates a new XML parser to be used by the other XML functions

	parser := xml_parser_create("UTF-8")
	// disable case-folding for this XML parser

	xml_parser_set_option(parser, XML_OPTION_CASE_FOLDING, 0)
	// sets the element handler functions for the XML parser

	xml_set_element_handler(parser, [$this, 'startSVGElementHandler'], [$this, 'endSVGElementHandler'])
	// sets the character data handler function for the XML parser

	xml_set_character_data_handler(parser, [$this, 'segSVGContentHandler'])
	// start parsing an XML document

	if !xml_parse(parser, svgdata) {
				error_message = fmt.Sprintf("SVG Error: %s at line %d", xml_error_string(xml_get_error_code(parser)), xml_get_current_line_number(parser))
				t.Error(error_message)
	}

	// free this XML parser

	xml_parser_free(parser)
	// >= PHP 7.0.0 "explicitly unset the reference to parser to avoid memory leaks"

	parser = nil
	// restore previous graphic state

	t._out(t.epsmarker + "Q")
	// restore graphic vars

	t.setGraphicVars(gvars)
	t.lasth = gvars["lasth"]
	if !Empty(border) {
				bx = t.x
				by = t.y
				t.x = ximg
				if t.rtl {
								t.x += w
				}
				t.y = y
				t.Cell(w, h, "", border, 0, "", 0, "", 0, true)
				t.x = bx
				t.y = by
	}

	if link {
				t.Link(ximg, y, w, h, link, 0)
	}

	// set pointer to align the next text/objects

	switch align {
	case "T":
		{
		t.y = y
		t.x = t.img_rb_x
		break
		}
	case "M":
		{
		t.y = y + round(h / 2)
		t.x = t.img_rb_x
		break
		}
	case "B":
		{
		t.y = t.img_rb_y
		t.x = t.img_rb_x
		break
		}
	case "N":
		{
		t.SetY(t.img_rb_y)
		break
		}
	default:
	}

	t.endlinex = t.img_rb_x
	// restore page break

	t.SetAutoPageBreak(page_break_mode, page_break_margin)
	t.cell_padding = cell_padding
}

func (t *TCPDF) convertSVGtMatrix(tm interface{}) interface{} {
		a := tm[0]
	b := -tm[1]
	c := -tm[2]
	d := tm[3]
	e := t.GetHTMLUnitToUnits(tm[4], 1, t.svgunit, false) * t.k
	f := -t.GetHTMLUnitToUnits(tm[5], 1, t.svgunit, false) * t.k
	x := 0
	y := t.h * t.k
	e = x * 1 - a - y * c + e
	f = y * 1 - d - x * b + f
	return []interface{}{
		a,
		b,
		c,
		d,
		e,
		f,
	}
}

func (t *TCPDF) sVGTransform(tm interface{}) {
		t.transform(t.convertSVGtMatrix(tm))
}

func (t *TCPDF) setSVGStyles(svgstyle interface{}, prevsvgstyle interface{}, x float64, y float64, w float64, h float64, clip_function string, clip_params interface{}) string {
		var stroke_style map[string]interface{}
	var tmp 
	var xb 
	var xa 
	var font_spacing interface{}
	var right float64
	var regs *[]interface{}
	var cx float64
	var font_weight interface{}
	var clip_path 
	var ya 
	var ch float64
	var newgradient 
	var clip_rule string
	var cw float64
	var cy float64
	var font_stretch interface{}
	var font_family string
	var rgba_matches *[]interface{}
	var r interface{}
	var font_size interface{}
	var yb 
	var left float64
	var top float64
	var gtm 
	var bbox interface{}
	var gradient 
	var bottom float64
	var font_style string
	x = 0
	y = 0
	w = 1
	h = 1
	clip_function = ""
	clip_params = []any{}
	if t.state != 2 {
				return
	}

	objstyle := ""
	minlen := 0.01 / t.k
	// minimum acceptable length

	if !svgstyle["opacity"] != nil {
				return objstyle
	}

	// clip-path

	regs := []interface{}{
	}
	if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)url\([\s]*\#([^\)]*)\)`, Input: svgstyle["clip-path"], Matches: &regs})== 1 {
				clip_path = t.svgclippaths[regs[1]]
				for _, cp := range clip_path {
					t.startSVGElementHandler("clip-path", cp["name"], cp["attribs"], cp["tm"])
				}
	}

	// opacity

	if svgstyle["opacity"] != 1 {
				t.SetAlpha(svgstyle["opacity"], "Normal", svgstyle["opacity"], false)
	}

	// color

	fill_color := convertHTMLColorToDec(svgstyle["color"], t.spot_colors)
	t.SetFillColorArray(fill_color)
	// text color

	text_color := convertHTMLColorToDec(svgstyle["text-color"], t.spot_colors)
	t.SetTextColorArray(text_color)
	// clip

	if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)rect\(([a-z0-9\-\.]*+)[\s]*+([a-z0-9\-\.]*+)[\s]*+([a-z0-9\-\.]*+)[\s]*+([a-z0-9\-\.]*+)\)`, Input: svgstyle["clip"], Matches: &regs})== 1 {
				top = ternary(regs[1] != nil,t.GetHTMLUnitToUnits(regs[1], 0, t.svgunit, false),0)
				right = ternary(regs[2] != nil,t.GetHTMLUnitToUnits(regs[2], 0, t.svgunit, false),0)
				bottom = ternary(regs[3] != nil,t.GetHTMLUnitToUnits(regs[3], 0, t.svgunit, false),0)
				left = ternary(regs[4] != nil,t.GetHTMLUnitToUnits(regs[4], 0, t.svgunit, false),0)
				cx = x + left
				cy = y + top
				cw = w - left - right
				ch = h - top - bottom
				if svgstyle["clip-rule"] == "evenodd" {
								clip_rule = "CNZ"
				} else {
								clip_rule = "CEO"
				}
				t.Rect(cx, cy, cw, ch, clip_rule, []interface{}{
				}, []interface{}{
				})
	}

	// fill

	regs = []interface{}{
	}
	if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)url\([\s]*\#([^\)]*)\)`, Input: svgstyle["fill"], Matches: &regs})== 1 {
				// gradient
				gradient = t.svggradients[regs[1]]
				if gradient["xref"] != nil {
								// reference to another gradient definition
								newgradient = t.svggradients[gradient["xref"]]
								newgradient["coords"] = gradient["coords"]
								newgradient["mode"] = gradient["mode"]
								newgradient["type"] = gradient["type"]
								newgradient["gradientUnits"] = gradient["gradientUnits"]
								if gradient["gradientTransform"] != nil {
													newgradient["gradientTransform"] = gradient["gradientTransform"]
								}
								gradient = newgradient
				}
				// save current Graphic State
				t._outSaveGraphicsState()
				// set clipping area
				if !Empty(clip_function) && method_exists(this, clip_function) {
								bbox = call_user_func_array([]interface{}{
									this,
									clip_function,
								}, clip_params)
								if !gradient["type"] != nil || gradient["type"] != 3 && IsArray(bbox) && len(bbox) == 4 {
													list(x, y, w, h) = bbox
								}
				}
				if gradient["mode"] == "measure" {
								if !gradient["coords"][4] != nil {
													gradient["coords"][4] = 0.5
								}
								if gradient["gradientTransform"] != nil && !Empty(gradient["gradientTransform"]) {
													gtm = gradient["gradientTransform"]
													// apply transformation matrix
													xa = gtm[0] * gradient["coords"][0] + gtm[2] * gradient["coords"][1] + gtm[4]
													ya = gtm[1] * gradient["coords"][0] + gtm[3] * gradient["coords"][1] + gtm[5]
													xb = gtm[0] * gradient["coords"][2] + gtm[2] * gradient["coords"][3] + gtm[4]
													yb = gtm[1] * gradient["coords"][2] + gtm[3] * gradient["coords"][3] + gtm[5]
													r = sqrt(pow(gtm[0] * gradient["coords"][4], 2) + pow(gtm[1] * gradient["coords"][4], 2))
													gradient["coords"][0] = xa
													gradient["coords"][1] = ya
													gradient["coords"][2] = xb
													gradient["coords"][3] = yb
													gradient["coords"][4] = r
								}
								// convert SVG coordinates to user units
								gradient["coords"][0] = t.GetHTMLUnitToUnits(gradient["coords"][0], 0, t.svgunit, false)
								gradient["coords"][1] = t.GetHTMLUnitToUnits(gradient["coords"][1], 0, t.svgunit, false)
								gradient["coords"][2] = t.GetHTMLUnitToUnits(gradient["coords"][2], 0, t.svgunit, false)
								gradient["coords"][3] = t.GetHTMLUnitToUnits(gradient["coords"][3], 0, t.svgunit, false)
								gradient["coords"][4] = t.GetHTMLUnitToUnits(gradient["coords"][4], 0, t.svgunit, false)
								if w <= minlen {
													w = minlen
								}
								if h <= minlen {
													h = minlen
								}
								// shift units
								if gradient["gradientUnits"] == "objectBoundingBox" {
													// convert to SVG coordinate system
													gradient["coords"][0] += x
													gradient["coords"][1] += y
													gradient["coords"][2] += x
													gradient["coords"][3] += y
								}
								// calculate percentages
								gradient["coords"][0] = gradient["coords"][0] - x / w
								gradient["coords"][1] = gradient["coords"][1] - y / h
								gradient["coords"][2] = gradient["coords"][2] - x / w
								gradient["coords"][3] = gradient["coords"][3] - y / h
								gradient["coords"][4] /= w
				} else if gradient["mode"] == "percentage" {
								for key, val := range gradient["coords"] {
									gradient["coords"][key] = IntVal(val) / 100
									if val < 0 {
															gradient["coords"][key] = 0
									} else if val > 1 {
															gradient["coords"][key] = 1
									}
								}
				}
				if gradient["type"] == 2 && gradient["coords"][0] == gradient["coords"][2] && gradient["coords"][1] == gradient["coords"][3] {
								// single color (no shading)
								gradient["coords"][0] = 1
								gradient["coords"][1] = 0
								gradient["coords"][2] = 0.999
								gradient["coords"][3] = 0
				}
				// swap Y coordinates
				tmp = gradient["coords"][1]
				gradient["coords"][1] = gradient["coords"][3]
				gradient["coords"][3] = tmp
				// set transformation map for gradient
				cy = t.h - y
				if gradient["type"] == 3 {
								// circular gradient
								cy -= gradient["coords"][1] * w + h
								h = w = max(w, h)
				} else {
								cy -= h
				}
				t._out(fmt.Sprintf("%f 0 0 %f %f %f cm", w * t.k, h * t.k, x * t.k, cy * t.k))
				if IsArray(gradient["stops"]) || gradient["stops"] instanceof Countable && len(gradient["stops"]) > 1 {
								t.Gradient(gradient["type"], gradient["coords"], gradient["stops"])
				}
	} else if svgstyle["fill"] != "none" {
				fill_color = convertHTMLColorToDec(svgstyle["fill"], t.spot_colors)
				if svgstyle["fill-opacity"] != 1 {
								t.SetAlpha(t.alpha["CA"], "Normal", svgstyle["fill-opacity"], false)
				}
				t.SetFillColorArray(fill_color)
				if svgstyle["fill-rule"] == "evenodd" {
								objstyle += "F*"
				} else {
								objstyle += "F"
				}
	}

	// stroke

	if svgstyle["stroke"] != "none" {
				if svgstyle["stroke-opacity"] != 1 {
								t.SetAlpha(svgstyle["stroke-opacity"], "Normal", t.alpha["ca"], false)
				} else if PregMatch(&ParamsPregMatch{Pattern: `(?i)rgba\(\d+%?,\s*\d+%?,\s*\d+%?,\s*(\d+(?:\.\d+)?)\)`, Input: svgstyle["stroke"], Matches: &rgba_matches}) {
								t.SetAlpha(rgba_matches[1], "Normal", t.alpha["ca"], false)
				}
				stroke_style = map[string]interface{}{
					"color": convertHTMLColorToDec(svgstyle["stroke"], t.spot_colors),
					"width": t.GetHTMLUnitToUnits(svgstyle["stroke-width"], 0, t.svgunit, false),
					"cap": svgstyle["stroke-linecap"],
					"join": svgstyle["stroke-linejoin"],
				}
				if svgstyle["stroke-dasharray"] != nil && !Empty(svgstyle["stroke-dasharray"]) && svgstyle["stroke-dasharray"] != "none" {
								stroke_style["dash"] = svgstyle["stroke-dasharray"]
				}
				t.SetLineStyle(stroke_style)
				objstyle += "D"
	}

	// font

	regs = []interface{}{
	}
	if !Empty(svgstyle["font"]) {
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)font-family[\s]*:[\s]*([^\;\"]*)`, Input: svgstyle["font"], Matches: &regs})== 1 {
								font_family = t.GetFontFamilyName(regs[1])
				} else {
								font_family = svgstyle["font-family"]
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)font-size[\s]*:[\s]*([^\s\;\"]*)`, Input: svgstyle["font"], Matches: &regs})== 1 {
								font_size = strings.TrimSpace(regs[1])
				} else {
								font_size = svgstyle["font-size"]
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)font-style[\s]*:[\s]*([^\s\;\"]*)`, Input: svgstyle["font"], Matches: &regs})== 1 {
								font_style = strings.TrimSpace(regs[1])
				} else {
								font_style = svgstyle["font-style"]
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)font-weight[\s]*:[\s]*([^\s\;\"]*)`, Input: svgstyle["font"], Matches: &regs})== 1 {
								font_weight = strings.TrimSpace(regs[1])
				} else {
								font_weight = svgstyle["font-weight"]
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)font-stretch[\s]*:[\s]*([^\s\;\"]*)`, Input: svgstyle["font"], Matches: &regs})== 1 {
								font_stretch = strings.TrimSpace(regs[1])
				} else {
								font_stretch = svgstyle["font-stretch"]
				}
				if PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)letter-spacing[\s]*:[\s]*([^\s\;\"]*)`, Input: svgstyle["font"], Matches: &regs})== 1 {
								font_spacing = strings.TrimSpace(regs[1])
				} else {
								font_spacing = svgstyle["letter-spacing"]
				}
	} else {
				font_family = t.GetFontFamilyName(svgstyle["font-family"])
				font_size = svgstyle["font-size"]
				font_style = svgstyle["font-style"]
				font_weight = svgstyle["font-weight"]
				font_stretch = svgstyle["font-stretch"]
				font_spacing = svgstyle["letter-spacing"]
	}

	font_size = t.GetHTMLFontUnits(font_size, t.svgstyles[0]["font-size"], prevsvgstyle["font-size"], t.svgunit)
	font_stretch = t.getCSSFontStretching(font_stretch, svgstyle["font-stretch"])
	font_spacing = t.getCSSFontSpacing(font_spacing, svgstyle["letter-spacing"])
	switch font_style {
	case "italic":
		{
		font_style = "I"
		break
		}
	case "oblique":
		{
		font_style = "I"
		break
		}
	default:
	case "normal":
		{
		font_style = ""
		break
		}
	}

	switch font_weight {
	case "bold":
	case "bolder":
		{
		font_style += "B"
		break
		}
	case "normal":
		{
		if Substr(&ParamsSubstr{s: font_family, start: -1}) == "I" && Substr(&ParamsSubstr{s: font_family, start: -2, length: 1}) == "B" {
						font_family = Substr(&ParamsSubstr{s: font_family, start: 0, length: -2}) + "I"
		} else if Substr(&ParamsSubstr{s: font_family, start: -1}) == "B" {
						font_family = Substr(&ParamsSubstr{s: font_family, start: 0, length: -1})
		}

		break
		}
	}

	switch svgstyle["text-decoration"] {
	case "underline":
		{
		font_style += "U"
		break
		}
	case "overline":
		{
		font_style += "O"
		break
		}
	case "line-through":
		{
		font_style += "D"
		break
		}
	default:
	case "none":
		{
		break
		}
	}

	t.SetFont(font_family, font_style, font_size)
	t.SetFontStretching(font_stretch)
	t.SetFontSpacing(font_spacing)
	return objstyle
}

func (t *TCPDF) sVGPath(d string, style string) interface{} {
		var y0 float64
	var angf float64
	var delta float64
	var xb float64
	var yoffset float64
	var cax float64
	var sin_ang float64
	var fs interface{}
	var ang interface{}
	var x0 float64
	var cmd interface{}
	var pie bool
	var dang float64
	var angle interface{}
	var yb float64
	var xa float64
	var cy float64
	var xoffset float64
	var numerator float64
	var ry2 float64
	var b float64
	var cos_ang float64
	var rx float64
	var ya float64
	var rawparams interface{}
	var cay float64
	var root float64
	var ry float64
	var params 
	var ya2 float64
	var xa2 float64
	var rx2 float64
	var fa interface{}
	var tmp float64
	var angs float64
	var cx float64
	var a float64
	style = ""
	if t.state != 2 {
				return
	}

	// set fill/stroke style

	op := getPathPaintOperator(style, "")
	if Empty(op) {
				return
	}

	paths := []interface{}{
	}
	d = preg_replace("/([0-9ACHLMQSTVZ])([\-\+])/si", "\\1 \\2", d)
	d = preg_replace("/(\.[0-9]+)(\.)/s", "\\1 \\2", d)
	preg_match_all("/([ACHLMQSTVZ])[\s]*([^ACHLMQSTVZ\"]*)/si", d, paths, PREG_SET_ORDER)
	x := 0
	y := 0
	x1 := 0
	y1 := 0
	x2 := 0
	y2 := 0
	xmin := 2147483647
	xmax := 0
	ymin := 2147483647
	ymax := 0
	xinitial := 0
	yinitial := 0
	relcoord := false
	minlen := 0.01 / t.k
	// minimum acceptable length (3 point)

	firstcmd := true
	// used to print first point

	// draw curve pieces

	for key, val := range paths {
		// get curve type

		cmd = strings.TrimSpace(val[1])
		if strings.ToLower(cmd) == cmd {
						// use relative coordinated instead of absolute
						relcoord = true
						xoffset = x
						yoffset = y
		} else {
						relcoord = false
						xoffset = 0
						yoffset = 0
		}

		params = []interface{}{
		}
		if val[2] != nil {
						// get curve parameters
						preg_match_all("/-?\d*\.?\d+/", strings.TrimSpace(val[2]), matches)
						rawparams = matches[0]
						params = []interface{}{
						}
						for ck, cp := range rawparams {
							params[ck] = t.GetHTMLUnitToUnits(cp, 0, t.svgunit, false)
							if abs(params[ck]) < minlen {
													// approximate little values to zero
													params[ck] = 0
							}
						}
		}

		// store current origin point

		x0 = x
		y0 = y
		switch strings.ToUpper(cmd) {
		case "M":
			{
			// moveto

			for ck, cp := range params {
				if ck % 2 == 0 {
										x = cp + xoffset
				} else {
										y = cp + yoffset
										if firstcmd || abs(x0 - x) >= minlen || abs(y0 - y) >= minlen {
																	if ck == 1 {
																									t._outPoint(x, y)
																									firstcmd = false
																									xinitial = x
																									yinitial = y
																	} else {
																									t._outLine(x, y)
																	}
																	x0 = x
																	y0 = y
										}
										xmin = min(xmin, x)
										ymin = min(ymin, y)
										xmax = max(xmax, x)
										ymax = max(ymax, y)
										if relcoord {
																	xoffset = x
																	yoffset = y
										}
				}

			}

			break
			}
		case "L":
			{
			// lineto

			for ck, cp := range params {
				if ck % 2 == 0 {
										x = cp + xoffset
				} else {
										y = cp + yoffset
										if abs(x0 - x) >= minlen || abs(y0 - y) >= minlen {
																	t._outLine(x, y)
																	x0 = x
																	y0 = y
										}
										xmin = min(xmin, x)
										ymin = min(ymin, y)
										xmax = max(xmax, x)
										ymax = max(ymax, y)
										if relcoord {
																	xoffset = x
																	yoffset = y
										}
				}

			}

			break
			}
		case "H":
			{
			// horizontal lineto

			for ck, cp := range params {
				x = cp + xoffset
				if abs(x0 - x) >= minlen || abs(y0 - y) >= minlen {
										t._outLine(x, y)
										x0 = x
										y0 = y
				}

				xmin = min(xmin, x)
				xmax = max(xmax, x)
				if relcoord {
										xoffset = x
				}

			}

			break
			}
		case "V":
			{
			// vertical lineto

			for ck, cp := range params {
				y = cp + yoffset
				if abs(x0 - x) >= minlen || abs(y0 - y) >= minlen {
										t._outLine(x, y)
										x0 = x
										y0 = y
				}

				ymin = min(ymin, y)
				ymax = max(ymax, y)
				if relcoord {
										yoffset = y
				}

			}

			break
			}
		case "C":
			{
			// curveto

			for ck, cp := range params {
				params[ck] = cp
				if ck + 1 % 6 == 0 {
										x1 = params[ck - 5] + xoffset
										y1 = params[ck - 4] + yoffset
										x2 = params[ck - 3] + xoffset
										y2 = params[ck - 2] + yoffset
										x = params[ck - 1] + xoffset
										y = params[ck] + yoffset
										t._outCurve(x1, y1, x2, y2, x, y)
										xmin = min(xmin, x, x1, x2)
										ymin = min(ymin, y, y1, y2)
										xmax = max(xmax, x, x1, x2)
										ymax = max(ymax, y, y1, y2)
										if relcoord {
																	xoffset = x
																	yoffset = y
										}
				}

			}

			break
			}
		case "S":
			{
			// shorthand/smooth curveto

			for ck, cp := range params {
				params[ck] = cp
				if ck + 1 % 4 == 0 {
										if key > 0 && strings.ToUpper(paths[key - 1][1]) == "C" || strings.ToUpper(paths[key - 1][1]) == "S" {
																	x1 = 2 * x - x2
																	y1 = 2 * y - y2
										} else {
																	x1 = x
																	y1 = y
										}
										x2 = params[ck - 3] + xoffset
										y2 = params[ck - 2] + yoffset
										x = params[ck - 1] + xoffset
										y = params[ck] + yoffset
										t._outCurve(x1, y1, x2, y2, x, y)
										xmin = min(xmin, x, x1, x2)
										ymin = min(ymin, y, y1, y2)
										xmax = max(xmax, x, x1, x2)
										ymax = max(ymax, y, y1, y2)
										if relcoord {
																	xoffset = x
																	yoffset = y
										}
				}

			}

			break
			}
		case "Q":
			{
			// quadratic Bezier curveto

			for ck, cp := range params {
				params[ck] = cp
				if ck + 1 % 4 == 0 {
										// convert quadratic points to cubic points
										x1 = params[ck - 3] + xoffset
										y1 = params[ck - 2] + yoffset
										xa = x + 2 * x1 / 3
										ya = y + 2 * y1 / 3
										x = params[ck - 1] + xoffset
										y = params[ck] + yoffset
										xb = x + 2 * x1 / 3
										yb = y + 2 * y1 / 3
										t._outCurve(xa, ya, xb, yb, x, y)
										xmin = min(xmin, x, xa, xb)
										ymin = min(ymin, y, ya, yb)
										xmax = max(xmax, x, xa, xb)
										ymax = max(ymax, y, ya, yb)
										if relcoord {
																	xoffset = x
																	yoffset = y
										}
				}

			}

			break
			}
		case "T":
			{
			// shorthand/smooth quadratic Bezier curveto

			for ck, cp := range params {
				params[ck] = cp
				if ck % 2 != 0 {
										if key > 0 && strings.ToUpper(paths[key - 1][1]) == "Q" || strings.ToUpper(paths[key - 1][1]) == "T" {
																	x1 = 2 * x - x1
																	y1 = 2 * y - y1
										} else {
																	x1 = x
																	y1 = y
										}
										// convert quadratic points to cubic points
										xa = x + 2 * x1 / 3
										ya = y + 2 * y1 / 3
										x = params[ck - 1] + xoffset
										y = params[ck] + yoffset
										xb = x + 2 * x1 / 3
										yb = y + 2 * y1 / 3
										t._outCurve(xa, ya, xb, yb, x, y)
										xmin = min(xmin, x, xa, xb)
										ymin = min(ymin, y, ya, yb)
										xmax = max(xmax, x, xa, xb)
										ymax = max(ymax, y, ya, yb)
										if relcoord {
																	xoffset = x
																	yoffset = y
										}
				}

			}

			break
			}
		case "A":
			{
			// elliptical arc

			for ck, cp := range params {
				params[ck] = cp
				if ck + 1 % 7 == 0 {
										x0 = x
										y0 = y
										rx = max(abs(params[ck - 6]), ., 000000001)
										ry = max(abs(params[ck - 5]), ., 000000001)
										ang = -rawparams[ck - 4]
										angle = deg2rad(ang)
										fa = rawparams[ck - 3]
										// large-arc-flag
										fs = rawparams[ck - 2]
										// sweep-flag
										x = params[ck - 1] + xoffset
										y = params[ck] + yoffset
										if abs(x0 - x) < minlen && abs(y0 - y) < minlen {
																	// endpoints are almost identical
																	xmin = min(xmin, x)
																	ymin = min(ymin, y)
																	xmax = max(xmax, x)
																	ymax = max(ymax, y)
										} else {
																	cos_ang = cos(angle)
																	sin_ang = sin(angle)
																	a = x0 - x / 2
																	b = y0 - y / 2
																	xa = a * cos_ang - b * sin_ang
																	ya = a * sin_ang + b * cos_ang
																	rx2 = rx * rx
																	ry2 = ry * ry
																	xa2 = xa * xa
																	ya2 = ya * ya
																	delta = xa2 / rx2 + ya2 / ry2
																	if delta > 1 {
																									rx *= sqrt(delta)
																									ry *= sqrt(delta)
																									rx2 = rx * rx
																									ry2 = ry * ry
																	}
																	numerator = rx2 * ry2 - rx2 * ya2 - ry2 * xa2
																	if numerator < 0 {
																									root = 0
																	} else {
																									root = sqrt(numerator / rx2 * ya2 + ry2 * xa2)
																	}
																	if fa == fs {
																									root *= -1
																	}
																	cax = root * rx * ya / ry
																	cay = -root * ry * xa / rx
																	// coordinates of ellipse center
																	cx = cax * cos_ang - cay * sin_ang + x0 + x / 2
																	cy = cax * sin_ang + cay * cos_ang + y0 + y / 2
																	// get angles
																	angs = getVectorsAngle(1, 0, xa - cax / rx, cay - ya / ry)
																	dang = getVectorsAngle(xa - cax / rx, ya - cay / ry, -xa - cax / rx, -ya - cay / ry)
																	if fs == 0 && dang > 0 {
																									dang -= 2 * M_PI
																	} else if fs == 1 && dang < 0 {
																									dang += 2 * M_PI
																	}
																	angf = angs - dang
																	if fs == 0 && angs > angf || fs == 1 && angs < angf {
																									// reverse angles
																									tmp = angs
																									angs = angf
																									angf = tmp
																	}
																	angs = round(rad2deg(angs), 6)
																	angf = round(rad2deg(angf), 6)
																	// covent angles to positive values
																	if angs < 0 && angf < 0 {
																									angs += 360
																									angf += 360
																	}
																	pie = false
																	if key == 0 && paths[key + 1][1] != nil && strings.TrimSpace(paths[key + 1][1]) == "z" {
																									pie = true
																	}
																	list(axmin, aymin, axmax, aymax) = t._outellipticalarc(cx, cy, rx, ry, ang, angs, angf, pie, 2, false, fs == 0, true)
																	xmin = min(xmin, x, axmin)
																	ymin = min(ymin, y, aymin)
																	xmax = max(xmax, x, axmax)
																	ymax = max(ymax, y, aymax)
										}
										if relcoord {
																	xoffset = x
																	yoffset = y
										}
				}

			}

			break
			}
		case "Z":
			{
			t._out("h")
			x = x0 = xinitial
			y = y0 = yinitial
			break
			}
		}

		firstcmd = false
	}

	// end foreach

	t._out(op)
	return []float64{
		xmin,
		ymin,
		xmax - xmin,
		ymax - ymin,
	}
}

func (t *TCPDF) removeTagNamespace(name string) {
		var parts interface{}
	if strings.Index(name, ":") != false {
				parts = strings.Split(":", name)
				return parts[sizeof(parts) - 1]
	}

	return name
}

func (t *TCPDF) startSVGElementHandler(parser interface{}, name string, attribs interface{}, ctm interface{}) {
		var svgclipmode bool
	var svgdefs []map[string]map[string][]map[string]interface{}
	var svgdefsmode bool
	var svggradients map[string][]float64
	var wr 
	var last_svgdefs_id interface{}
	var svgtext string
	var svgclipid float64
	var d interface{}
	var fit string
	var tmp 
	var svgtextmode 
	var obstyle interface{}
	var vy 
	var svgclippaths []
	var findroot interface{}
	var hr 
	var aspectX string
	var vw 
	var child_elements interface{}
	var svgdefid interface{}
	var imgtype interface{}
	var testscrtype interface{}
	var vh 
	var vx 
	var tm []float64
	var svgcliptm [][]float64
	var _SERVER string
	var offset float64
	var newtm []interface{}
	var ax 
	var aspectY string
	var use interface{}
	var svggradientid float64
	var m *[]interface{}
	var ay float64
	var attrval *[]interface{}
	ctm = []any{}
	name = t.removeTagNamespace(name)
	// check if we are in clip mode

	if t.svgclipmode {
				t.svgclippaths[t.svgclipid] = append(t.svgclippaths[t.svgclipid], map[string]interface{}{
					"name": name,
					"attribs": attribs,
					"tm": t.svgcliptm[t.svgclipid],
				}...)
				return
	}

	if t.svgdefsmode && !slices.Contains([]string{
		"clipPath",
		"linearGradient",
		"radialGradient",
		"stop",
	}, name) {
				if attribs["id"] != nil {
								attribs["child_elements"] = []interface{}{
								}
								t.svgdefs[attribs["id"]] = map[string]interface{}{
									"name": name,
									"attribs": attribs,
								}
								return
				}
				if end(t.svgdefs) != FALSE {
								last_svgdefs_id = key(t.svgdefs)
								if t.svgdefs[last_svgdefs_id]["attribs"]["child_elements"] != nil {
													attribs["id"] = "DF_" + len(t.svgdefs[last_svgdefs_id]["attribs"]["child_elements"]) + 1
													t.svgdefs[last_svgdefs_id]["attribs"]["child_elements"][attribs["id"]] = map[string]interface{}{
														"name": name,
														"attribs": attribs,
													}
													return
								}
				}
				return
	}

	clipping := false
	if parser == "clip-path" {
				// set clipping mode
				clipping = true
	}

	// get styling properties

	prev_svgstyle := t.svgstyles[max(0, len(t.svgstyles) - 1)]
	// previous style

	svgstyle := t.svgstyles[0]
	// set default style

	if clipping && !attribs["fill"] != nil && !attribs["style"] != nil || !PregMatch(&ParamsPregMatch{Pattern: `(?s)(?i)[;\"\s]{1}fill[\s]*:[\s]*([^;\"]*)`, Input: attribs["style"], Matches: &attrval}) == 0 {
				// default fill attribute for clipping
				attribs["fill"] = "none"
	}

	if attribs["style"] != nil && !empty_string(attribs["style"]) && attribs["style"][0] != ";" {
				// fix style for regular expression
				attribs["style"] = ";" + attribs["style"]
	}

	for key, val := range prev_svgstyle {
		if slices.Contains(svginheritprop, key) {
						// inherit previous value
						svgstyle[key] = val
		}

		if attribs[key] != nil && !empty_string(attribs[key]) {
						// specific attribute settings
						if attribs[key] == "inherit" {
											svgstyle[key] = val
						} else {
											svgstyle[key] = attribs[key]
						}
		} else if attribs["style"] != nil && !empty_string(attribs["style"]) {
						// CSS style syntax
						attrval = []interface{}{
						}
						if PregMatch(&ParamsPregMatch{Pattern: "/[;\"\s]{1}" + key + "[\s]*:[\s]*([^;\"]*)/si", Input: attribs["style"], Matches: &attrval}) == 1 && attrval[1] != nil {
											if attrval[1] == "inherit" {
																	svgstyle[key] = val
											} else {
																	svgstyle[key] = attrval[1]
											}
						}
		}

	}

	// transformation matrix

	if !Empty(ctm) {
				tm = ctm
	} else {
				tm = []float64{
					1,
					0,
					0,
					1,
					0,
					0,
				}
	}

	if attribs["transform"] != nil && !Empty(attribs["transform"]) {
				tm = getTransformationMatrixProduct(tm, getSVGTransformMatrix(attribs["transform"]))
	}

	svgstyle["transfmatrix"] = tm
	invisible := false
	if svgstyle["visibility"] == "hidden" || svgstyle["visibility"] == "collapse" || svgstyle["display"] == "none" {
				// the current graphics element is invisible (nothing is painted)
				invisible = true
	}

	// process tag

	switch name {
	case "defs":
		{
		t.svgdefsmode = true
		break
		}
	case "clipPath":
		{
		if invisible {
						break
		}

		t.svgclipmode = true
		if !attribs["id"] != nil {
						attribs["id"] = "CP_" + len(t.svgcliptm) + 1
		}

		t.svgclipid = attribs["id"]
		t.svgclippaths[t.svgclipid] = []interface{}{
		}
		t.svgcliptm[t.svgclipid] = tm
		break
		}
	case "svg":
		{
		// start of SVG object

		if t.svg_tag_depth++ <= 1 {
						break
		}

		// inner SVG

		t.svgstyles = append(t.svgstyles, svgstyle)
		t.StartTransform()
		svgX := ternary(attribs["x"] != nil,attribs["x"],0)
		svgY := ternary(attribs["y"] != nil,attribs["y"],0)
		svgW := ternary(attribs["width"] != nil,attribs["width"],0)
		svgH := ternary(attribs["height"] != nil,attribs["height"],0)
		// set x, y position using transform matrix

		tm = getTransformationMatrixProduct(tm, []interface{}{
			1,
			0,
			0,
			1,
			svgX,
			svgY,
		})
		t.sVGTransform(tm)
		// set clipping for width and height

		x := 0
		y := 0
		w := ternary(attribs["width"] != nil,t.GetHTMLUnitToUnits(attribs["width"], 0, t.svgunit, false),t.w)
		h := ternary(attribs["height"] != nil,t.GetHTMLUnitToUnits(attribs["height"], 0, t.svgunit, false),t.h)
		// draw clipping rect

		t.Rect(x, y, w, h, "CNZ", []interface{}{
		}, []interface{}{
		})
		// parse viewbox, calculate extra transformation matrix

		if attribs["viewBox"] != nil {
						tmp = []interface{}{
						}
						preg_match_all("/[0-9]+/", attribs["viewBox"], tmp)
						tmp = tmp[0]
						if sizeof(tmp) == 4 {
											vx = tmp[0]
											vy = tmp[1]
											vw = tmp[2]
											vh = tmp[3]
											// get aspect ratio
											tmp = []interface{}{
											}
											aspectX = "xMid"
											aspectY = "YMid"
											fit = "meet"
											if attribs["preserveAspectRatio"] != nil {
																	if attribs["preserveAspectRatio"] == "none" {
																								fit = "none"
																	} else {
																								preg_match_all("/[a-zA-Z]+/", attribs["preserveAspectRatio"], tmp)
																								tmp = tmp[0]
																								if sizeof(tmp) == 2 && len(tmp[0]) == 8 && slices.Contains([]string{
																									"meet",
																									"slice",
																									"none",
																								}, tmp[1]) {
																																aspectX = Substr(&ParamsSubstr{s: tmp[0], start: 0, length: 4})
																																aspectY = Substr(&ParamsSubstr{s: tmp[0], start: 4, length: 4})
																																fit = tmp[1]
																								}
																	}
											}
											wr = svgW / vw
											hr = svgH / vh
											ax = ay = 0
											if fit == "meet" && hr < wr || fit == "slice" && hr > wr {
																	if aspectX == "xMax" {
																								ax = vw * wr / hr - vw
																	}
																	if aspectX == "xMid" {
																								ax = vw * wr / hr - vw / 2
																	}
																	wr = hr
											} else if fit == "meet" && hr > wr || fit == "slice" && hr < wr {
																	if aspectY == "YMax" {
																								ay = vh * hr / wr - vh
																	}
																	if aspectY == "YMid" {
																								ay = vh * hr / wr - vh / 2
																	}
																	hr = wr
											}
											newtm = []interface{}{
												wr,
												0,
												0,
												hr,
												wr * ax - vx - svgX,
												hr * ay - vy - svgY,
											}
											tm = getTransformationMatrixProduct(tm, newtm)
											t.sVGTransform(tm)
						}
		}

		t.setSVGStyles(svgstyle, prev_svgstyle)
		break
		}
	case "g":
		{
		// group together related graphics elements

		t.svgstyles = append(t.svgstyles, svgstyle)
		t.StartTransform()
		x = ternary(attribs["x"] != nil,attribs["x"],0)
		y = ternary(attribs["y"] != nil,attribs["y"],0)
		w = 1
		// (isset($attribs['width'])?$attribs['width']:1);

		h = 1
		// (isset($attribs['height'])?$attribs['height']:1);

		tm = getTransformationMatrixProduct(tm, []float64{
			w,
			0,
			0,
			h,
			x,
			y,
		})
		t.sVGTransform(tm)
		t.setSVGStyles(svgstyle, prev_svgstyle)
		break
		}
	case "linearGradient":
		{
		if t.pdfa_mode && t.pdfa_version < 2 {
						break
		}

		if !attribs["id"] != nil {
						attribs["id"] = "GR_" + len(t.svggradients) + 1
		}

		t.svggradientid = attribs["id"]
		t.svggradients[t.svggradientid] = []interface{}{
		}
		t.svggradients[t.svggradientid]["type"] = 2
		t.svggradients[t.svggradientid]["stops"] = []interface{}{
		}
		if attribs["gradientUnits"] != nil {
						t.svggradients[t.svggradientid]["gradientUnits"] = attribs["gradientUnits"]
		} else {
						t.svggradients[t.svggradientid]["gradientUnits"] = "objectBoundingBox"
		}

		// $attribs['spreadMethod']

		if !attribs["x1"] != nil && !attribs["y1"] != nil && !attribs["x2"] != nil && !attribs["y2"] != nil || attribs["x1"] != nil && Substr(&ParamsSubstr{s: attribs["x1"], start: -1}) == "%" || attribs["y1"] != nil && Substr(&ParamsSubstr{s: attribs["y1"], start: -1}) == "%" || attribs["x2"] != nil && Substr(&ParamsSubstr{s: attribs["x2"], start: -1}) == "%" || attribs["y2"] != nil && Substr(&ParamsSubstr{s: attribs["y2"], start: -1}) == "%" {
						t.svggradients[t.svggradientid]["mode"] = "percentage"
		} else {
						t.svggradients[t.svggradientid]["mode"] = "measure"
		}

		x1 := ternary(attribs["x1"] != nil,attribs["x1"],"0")
		y1 := ternary(attribs["y1"] != nil,attribs["y1"],"0")
		x2 := ternary(attribs["x2"] != nil,attribs["x2"],"100")
		y2 := ternary(attribs["y2"] != nil,attribs["y2"],"0")
		if attribs["gradientTransform"] != nil {
						t.svggradients[t.svggradientid]["gradientTransform"] = getSVGTransformMatrix(attribs["gradientTransform"])
		}

		t.svggradients[t.svggradientid]["coords"] = []interface{}{
			x1,
			y1,
			x2,
			y2,
		}
		if attribs["xlink:href"] != nil && !Empty(attribs["xlink:href"]) {
						// gradient is defined on another place
						t.svggradients[t.svggradientid]["xref"] = Substr(&ParamsSubstr{s: attribs["xlink:href"], start: 1})
		}

		break
		}
	case "radialGradient":
		{
		if t.pdfa_mode && t.pdfa_version < 2 {
						break
		}

		if !attribs["id"] != nil {
						attribs["id"] = "GR_" + len(t.svggradients) + 1
		}

		t.svggradientid = attribs["id"]
		t.svggradients[t.svggradientid] = []interface{}{
		}
		t.svggradients[t.svggradientid]["type"] = 3
		t.svggradients[t.svggradientid]["stops"] = []interface{}{
		}
		if attribs["gradientUnits"] != nil {
						t.svggradients[t.svggradientid]["gradientUnits"] = attribs["gradientUnits"]
		} else {
						t.svggradients[t.svggradientid]["gradientUnits"] = "objectBoundingBox"
		}

		// $attribs['spreadMethod']

		if !attribs["cx"] != nil && !attribs["cy"] != nil || attribs["cx"] != nil && Substr(&ParamsSubstr{s: attribs["cx"], start: -1}) == "%" || attribs["cy"] != nil && Substr(&ParamsSubstr{s: attribs["cy"], start: -1}) == "%" {
						t.svggradients[t.svggradientid]["mode"] = "percentage"
		} else if attribs["r"] != nil && is_numeric(attribs["r"]) && attribs["r"] <= 1 {
						t.svggradients[t.svggradientid]["mode"] = "ratio"
		} else {
						t.svggradients[t.svggradientid]["mode"] = "measure"
		}

		cx := ternary(attribs["cx"] != nil,attribs["cx"],0.5)
		cy := ternary(attribs["cy"] != nil,attribs["cy"],0.5)
		fx := ternary(attribs["fx"] != nil,attribs["fx"],cx)
		fy := ternary(attribs["fy"] != nil,attribs["fy"],cy)
		r := ternary(attribs["r"] != nil,attribs["r"],0.5)
		if attribs["gradientTransform"] != nil {
						t.svggradients[t.svggradientid]["gradientTransform"] = getSVGTransformMatrix(attribs["gradientTransform"])
		}

		t.svggradients[t.svggradientid]["coords"] = []interface{}{
			cx,
			cy,
			fx,
			fy,
			r,
		}
		if attribs["xlink:href"] != nil && !Empty(attribs["xlink:href"]) {
						// gradient is defined on another place
						t.svggradients[t.svggradientid]["xref"] = Substr(&ParamsSubstr{s: attribs["xlink:href"], start: 1})
		}

		break
		}
	case "stop":
		{
		// gradient stops

		if Substr(&ParamsSubstr{s: attribs["offset"], start: -1}) == "%" {
						offset = FloatVal(Substr(&ParamsSubstr{s: attribs["offset"], start: 0, length: -1})) / 100
		} else {
						offset = FloatVal(attribs["offset"])
						if offset > 1 {
											offset /= 100
						}
		}

		stop_color := ternary(svgstyle["stop-color"] != nil,convertHTMLColorToDec(svgstyle["stop-color"], t.spot_colors),"black")
		opacity := ternary(svgstyle["stop-opacity"] != nil,svgstyle["stop-opacity"],1)
		t.svggradients[t.svggradientid]["stops"] = append(t.svggradients[t.svggradientid]["stops"], map[string]interface{}{
			"offset": offset,
			"color": stop_color,
			"opacity": opacity,
		}...)
		break
		}
	case "path":
		{
		if invisible {
						break
		}

		if attribs["d"] != nil {
						d = strings.TrimSpace(attribs["d"])
						if !Empty(d) {
											x = ternary(attribs["x"] != nil,attribs["x"],0)
											y = ternary(attribs["y"] != nil,attribs["y"],0)
											w = ternary(attribs["width"] != nil,attribs["width"],1)
											h = ternary(attribs["height"] != nil,attribs["height"],1)
											tm = getTransformationMatrixProduct(tm, []float64{
												w,
												0,
												0,
												h,
												x,
												y,
											})
											if clipping {
																	t.sVGTransform(tm)
																	t.sVGPath(d, "CNZ")
											} else {
																	t.StartTransform()
																	t.sVGTransform(tm)
																	obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, w, h, "SVGPath", []interface{}{
																		d,
																		"CNZ",
																	})
																	if !Empty(obstyle) {
																								t.sVGPath(d, obstyle)
																	}
																	t.StopTransform()
											}
						}
		}

		break
		}
	case "rect":
		{
		if invisible {
						break
		}

		x = ternary(attribs["x"] != nil,t.GetHTMLUnitToUnits(attribs["x"], 0, t.svgunit, false),0)
		y = ternary(attribs["y"] != nil,t.GetHTMLUnitToUnits(attribs["y"], 0, t.svgunit, false),0)
		w = ternary(attribs["width"] != nil,t.GetHTMLUnitToUnits(attribs["width"], 0, t.svgunit, false),0)
		h = ternary(attribs["height"] != nil,t.GetHTMLUnitToUnits(attribs["height"], 0, t.svgunit, false),0)
		rx := ternary(attribs["rx"] != nil,t.GetHTMLUnitToUnits(attribs["rx"], 0, t.svgunit, false),0)
		ry := ternary(attribs["ry"] != nil,t.GetHTMLUnitToUnits(attribs["ry"], 0, t.svgunit, false),rx)
		if clipping {
						t.sVGTransform(tm)
						t.RoundedRectXY(x, y, w, h, rx, ry, "1111", "CNZ", []interface{}{
						}, []interface{}{
						})
		} else {
						t.StartTransform()
						t.sVGTransform(tm)
						obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, w, h, "RoundedRectXY", []interface{}{
							x,
							y,
							w,
							h,
							rx,
							ry,
							"1111",
							"CNZ",
						})
						if !Empty(obstyle) {
											t.RoundedRectXY(x, y, w, h, rx, ry, "1111", obstyle, []interface{}{
											}, []interface{}{
											})
						}
						t.StopTransform()
		}

		break
		}
	case "circle":
		{
		if invisible {
						break
		}

		r = ternary(attribs["r"] != nil,t.GetHTMLUnitToUnits(attribs["r"], 0, t.svgunit, false),0)
		cx = ternary(attribs["cx"] != nil,t.GetHTMLUnitToUnits(attribs["cx"], 0, t.svgunit, false),ternary(attribs["x"] != nil,t.GetHTMLUnitToUnits(attribs["x"], 0, t.svgunit, false),0))
		cy = ternary(attribs["cy"] != nil,t.GetHTMLUnitToUnits(attribs["cy"], 0, t.svgunit, false),ternary(attribs["y"] != nil,t.GetHTMLUnitToUnits(attribs["y"], 0, t.svgunit, false),0))
		x = cx - r
		y = cy - r
		w = 2 * r
		h = w
		if clipping {
						t.sVGTransform(tm)
						t.Circle(cx, cy, r, 0, 360, "CNZ", []interface{}{
						}, []interface{}{
						}, 8)
		} else {
						t.StartTransform()
						t.sVGTransform(tm)
						obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, w, h, "Circle", []interface{}{
							cx,
							cy,
							r,
							0,
							360,
							"CNZ",
						})
						if !Empty(obstyle) {
											t.Circle(cx, cy, r, 0, 360, obstyle, []interface{}{
											}, []interface{}{
											}, 8)
						}
						t.StopTransform()
		}

		break
		}
	case "ellipse":
		{
		if invisible {
						break
		}

		rx = ternary(attribs["rx"] != nil,t.GetHTMLUnitToUnits(attribs["rx"], 0, t.svgunit, false),0)
		ry = ternary(attribs["ry"] != nil,t.GetHTMLUnitToUnits(attribs["ry"], 0, t.svgunit, false),0)
		cx = ternary(attribs["cx"] != nil,t.GetHTMLUnitToUnits(attribs["cx"], 0, t.svgunit, false),ternary(attribs["x"] != nil,t.GetHTMLUnitToUnits(attribs["x"], 0, t.svgunit, false),0))
		cy = ternary(attribs["cy"] != nil,t.GetHTMLUnitToUnits(attribs["cy"], 0, t.svgunit, false),ternary(attribs["y"] != nil,t.GetHTMLUnitToUnits(attribs["y"], 0, t.svgunit, false),0))
		x = cx - rx
		y = cy - ry
		w = 2 * rx
		h = 2 * ry
		if clipping {
						t.sVGTransform(tm)
						t.Ellipse(cx, cy, rx, ry, 0, 0, 360, "CNZ", []interface{}{
						}, []interface{}{
						}, 8)
		} else {
						t.StartTransform()
						t.sVGTransform(tm)
						obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, w, h, "Ellipse", []interface{}{
							cx,
							cy,
							rx,
							ry,
							0,
							0,
							360,
							"CNZ",
						})
						if !Empty(obstyle) {
											t.Ellipse(cx, cy, rx, ry, 0, 0, 360, obstyle, []interface{}{
											}, []interface{}{
											}, 8)
						}
						t.StopTransform()
		}

		break
		}
	case "line":
		{
		if invisible {
						break
		}

		x1 = ternary(attribs["x1"] != nil,t.GetHTMLUnitToUnits(attribs["x1"], 0, t.svgunit, false),0)
		y1 = ternary(attribs["y1"] != nil,t.GetHTMLUnitToUnits(attribs["y1"], 0, t.svgunit, false),0)
		x2 = ternary(attribs["x2"] != nil,t.GetHTMLUnitToUnits(attribs["x2"], 0, t.svgunit, false),0)
		y2 = ternary(attribs["y2"] != nil,t.GetHTMLUnitToUnits(attribs["y2"], 0, t.svgunit, false),0)
		x = x1
		y = y1
		w = abs(x2 - x1)
		h = abs(y2 - y1)
		if !clipping {
						t.StartTransform()
						t.sVGTransform(tm)
						obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, w, h, "Line", []interface{}{
							x1,
							y1,
							x2,
							y2,
						})
						t.Line(x1, y1, x2, y2)
						t.StopTransform()
		}

		break
		}
	case "polyline":
	case "polygon":
		{
		if invisible {
						break
		}

		points := ternary(attribs["points"] != nil,attribs["points"],"0 0")
		points = strings.TrimSpace(points)
		// note that point may use a complex syntax not covered here

		points = Preg_split(&ParamsPregSplit{pattern: phpRegexToGo("/[\,\s]+/si"), input: points.(string)})
		if len(points) < 4 {
						break
		}

		p := []interface{}{
		}
		xmin := 2147483647
		xmax := 0
		ymin := 2147483647
		ymax := 0
		for key, val := range points {
			p[key] = t.GetHTMLUnitToUnits(val, 0, t.svgunit, false)
			if key % 2 == 0 {
								// X coordinate
								xmin = min(xmin, p[key])
								xmax = max(xmax, p[key])
			} else {
								// Y coordinate
								ymin = min(ymin, p[key])
								ymax = max(ymax, p[key])
			}

		}

		x = xmin
		y = ymin
		w = xmax - xmin
		h = ymax - ymin
		if name == "polyline" {
						t.StartTransform()
						t.sVGTransform(tm)
						obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, w, h, "PolyLine", []string{
							p,
							"CNZ",
						})
						if !Empty(obstyle) {
											t.PolyLine(p, obstyle, []interface{}{
											}, []interface{}{
											})
						}
						t.StopTransform()
		} else {
						// polygon
						if clipping {
											t.sVGTransform(tm)
											t.Polygon(p, "CNZ", []interface{}{
											}, []interface{}{
											}, true)
						} else {
											t.StartTransform()
											t.sVGTransform(tm)
											obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, w, h, "Polygon", []string{
												p,
												"CNZ",
											})
											if !Empty(obstyle) {
																	t.Polygon(p, obstyle, []interface{}{
																	}, []interface{}{
																	}, true)
											}
											t.StopTransform()
						}
		}

		break
		}
	case "image":
		{
		if invisible {
						break
		}

		if !attribs["xlink:href"] != nil || Empty(attribs["xlink:href"]) {
						break
		}

		x = ternary(attribs["x"] != nil,t.GetHTMLUnitToUnits(attribs["x"], 0, t.svgunit, false),0)
		y = ternary(attribs["y"] != nil,t.GetHTMLUnitToUnits(attribs["y"], 0, t.svgunit, false),0)
		w = ternary(attribs["width"] != nil,t.GetHTMLUnitToUnits(attribs["width"], 0, t.svgunit, false),0)
		h = ternary(attribs["height"] != nil,t.GetHTMLUnitToUnits(attribs["height"], 0, t.svgunit, false),0)
		img := attribs["xlink:href"]
		if !clipping {
						t.StartTransform()
						t.sVGTransform(tm)
						obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, w, h)
						if PregMatch(&ParamsPregMatch{Pattern: `(?s)^data:image\`, Input: img, Matches: &m}) > 0 {
											// embedded image encoded as base64
											img = "@" + base64_decode(Substr(&ParamsSubstr{s: img, start: len(m[0])}))
						} else {
											// fix image path
											if !empty_string(t.svgdir) && img[0] == "." || basename(img) == img {
																	// replace relative path with full server path
																	img = t.svgdir + "/" + img
											}
											if img[0] == "/" && !Empty(_SERVER["DOCUMENT_ROOT"]) && _SERVER["DOCUMENT_ROOT"] != "/" {
																	findroot = strings.Index(img, _SERVER["DOCUMENT_ROOT"])
																	if findroot == false || findroot > 1 {
																								if Substr(&ParamsSubstr{s: _SERVER["DOCUMENT_ROOT"], start: -1}) == "/" {
																																img = Substr(&ParamsSubstr{s: _SERVER["DOCUMENT_ROOT"], start: 0, length: -1}) + img
																								} else {
																																img = _SERVER["DOCUMENT_ROOT"] + img
																								}
																	}
											}
											img = urldecode(img)
											testscrtype = parse_url(img)
											if Empty(testscrtype["query"]) {
																	// convert URL to server path
																	img = strings.ReplaceAll(img, K_PATH_URL, K_PATH_MAIN)
											} else if PregMatch(&ParamsPregMatch{Pattern: `^https?://`, Input: img}) != 1 {
																	// convert server path to URL
																	img = strings.ReplaceAll(img, K_PATH_MAIN, K_PATH_URL)
											}
						}
						// get image type
						imgtype = getImageFileType(img)
						if imgtype == "eps" || imgtype == "ai" {
											t.ImageEps(img, x, y, w, h)
						} else if imgtype == "svg" {
											// store SVG vars
											svggradients = t.svggradients
											svggradientid = t.svggradientid
											svgdefsmode = t.svgdefsmode
											svgdefs = t.svgdefs
											svgclipmode = t.svgclipmode
											svgclippaths = t.svgclippaths
											svgcliptm = t.svgcliptm
											svgclipid = t.svgclipid
											svgtext = t.svgtext
											svgtextmode = t.svgtextmode
											t.ImageSVG(img, x, y, w, h)
											// restore SVG vars
											t.svggradients = svggradients
											t.svggradientid = svggradientid
											t.svgdefsmode = svgdefsmode
											t.svgdefs = svgdefs
											t.svgclipmode = svgclipmode
											t.svgclippaths = svgclippaths
											t.svgcliptm = svgcliptm
											t.svgclipid = svgclipid
											t.svgtext = svgtext
											t.svgtextmode = svgtextmode
						} else {
											t.Image(img, x, y, w, h)
						}
						t.StopTransform()
		}

		break
		}
	case "text":
	case "tspan":
		{
		if t.svgtextmode["text-anchor"] != nil && !Empty(t.svgtext) {
						// @TODO: unsupported feature
		}

		// only basic support - advanced features must be implemented

		t.svgtextmode["invisible"] = invisible
		if invisible {
						break
		}

		t.svgstyles = append(t.svgstyles, svgstyle)
		if attribs["x"] != nil {
						x = t.GetHTMLUnitToUnits(attribs["x"], 0, t.svgunit, false)
		} else if name == "tspan" {
						x = t.x
		} else {
						x = 0
		}

		if attribs["dx"] != nil {
						x += t.GetHTMLUnitToUnits(attribs["dx"], 0, t.svgunit, false)
		}

		if attribs["y"] != nil {
						y = t.GetHTMLUnitToUnits(attribs["y"], 0, t.svgunit, false)
		} else if name == "tspan" {
						y = t.y
		} else {
						y = 0
		}

		if attribs["dy"] != nil {
						y += t.GetHTMLUnitToUnits(attribs["dy"], 0, t.svgunit, false)
		}

		svgstyle["text-color"] = svgstyle["fill"]
		t.svgtext = ""
		if svgstyle["text-anchor"] != nil {
						t.svgtextmode["text-anchor"] = svgstyle["text-anchor"]
		} else {
						t.svgtextmode["text-anchor"] = "start"
		}

		if svgstyle["direction"] != nil {
						if svgstyle["direction"] == "rtl" {
											t.svgtextmode["rtl"] = true
						} else {
											t.svgtextmode["rtl"] = false
						}
		} else {
						t.svgtextmode["rtl"] = false
		}

		if svgstyle["stroke"] != nil && svgstyle["stroke"] != "none" && svgstyle["stroke-width"] != nil && svgstyle["stroke-width"] > 0 {
						t.svgtextmode["stroke"] = t.GetHTMLUnitToUnits(svgstyle["stroke-width"], 0, t.svgunit, false)
		} else {
						t.svgtextmode["stroke"] = false
		}

		t.StartTransform()
		t.sVGTransform(tm)
		obstyle = t.setSVGStyles(svgstyle, prev_svgstyle, x, y, 1, 1)
		t.x = x
		t.y = y
		break
		}
	case "use":
		{
		if attribs["xlink:href"] != nil && !Empty(attribs["xlink:href"]) {
						svgdefid = Substr(&ParamsSubstr{s: attribs["xlink:href"], start: 1})
						if t.svgdefs[svgdefid] != nil {
											use = t.svgdefs[svgdefid]
											if attribs["xlink:href"] != nil {
																	delete(attribs, "xlink:href")
											}
											if attribs["id"] != nil {
																	delete(attribs, "id")
											}
											if use["attribs"]["x"] != nil && attribs["x"] != nil {
																	attribs["x"] += use["attribs"]["x"]
											}
											if use["attribs"]["y"] != nil && attribs["y"] != nil {
																	attribs["y"] += use["attribs"]["y"]
											}
											if Empty(attribs["style"]) {
																	attribs["style"] = ""
											}
											if !Empty(use["attribs"]["style"]) {
																	// merge styles
																	attribs["style"] = strings.ReplaceAll(";" + use["attribs"]["style"] + attribs["style"], ";;", ";")
											}
											attribs = append(use["attribs"], attribs...)
											t.startSVGElementHandler(parser, use["name"], attribs)
											return
						}
		}

		break
		}
	default:
	}

	// end of switch

	// process child elements

	if !Empty(attribs["child_elements"]) {
				child_elements = attribs["child_elements"]
				delete(attribs, "child_elements")
				for _, child_element := range child_elements {
					if Empty(child_element["attribs"]["closing_tag"]) {
										t.startSVGElementHandler("child-tag", child_element["name"], child_element["attribs"])
					} else {
										if child_element["attribs"]["content"] != nil {
																t.svgtext = child_element["attribs"]["content"]
										}
										t.endSVGElementHandler("child-tag", child_element["name"])
					}
				}
	}

}

func (t *TCPDF) endSVGElementHandler(parser interface{}, name string) {
		var tmpy float64
	var tmpx float64
	var last_svgdefs_id interface{}
	name = t.removeTagNamespace(name)
	if t.svgdefsmode && !slices.Contains([]string{
		"defs",
		"clipPath",
		"linearGradient",
		"radialGradient",
		"stop",
	}, name) {
				if end(t.svgdefs) != FALSE {
								last_svgdefs_id = key(t.svgdefs)
								if t.svgdefs[last_svgdefs_id]["attribs"]["child_elements"] != nil {
													for _, child_element := range t.svgdefs[last_svgdefs_id]["attribs"]["child_elements"] {
														if child_element["attribs"]["id"] != nil && child_element["name"] == name {
																					t.svgdefs[last_svgdefs_id]["attribs"]["child_elements"][child_element["attribs"]["id"] + "_CLOSE"] = map[string]interface{}{
																						"name": name,
																						"attribs": map[string]interface{}{
																							"closing_tag": TRUE,
																							"content": t.svgtext,
																						},
																					}
																					return
														}
													}
													if t.svgdefs[last_svgdefs_id]["name"] == name {
																			t.svgdefs[last_svgdefs_id]["attribs"]["child_elements"][last_svgdefs_id + "_CLOSE"] = map[string]interface{}{
																				"name": name,
																				"attribs": map[string]interface{}{
																					"closing_tag": TRUE,
																					"content": t.svgtext,
																				},
																			}
																			return
													}
								}
				}
				return
	}

	switch name {
	case "defs":
		{
		t.svgdefsmode = false
		break
		}
	case "clipPath":
		{
		t.svgclipmode = false
		break
		}
	case "svg":
		{
		if t.svg_tag_depth-- <= 0 {
						break
		}

	case "g":
		{
		// ungroup: remove last style from array

		t.svgstyles = t.svgstyles[:len(t.svgstyles)-1]
		t.StopTransform()
		break
		}
	case "text":
	case "tspan":
		{
		if t.svgtextmode["invisible"] {
						// This implementation must be fixed to following the rule:
						// If the 'visibility' property is set to hidden on a 'tspan', 'tref' or 'altGlyph' element, then the text is invisible but still takes up space in text layout calculations.
						break
		}

		// print text

		text := t.svgtext
		// $text = $this->stringTrim($text);

		textlen := t.GetStringWidth(text)
		if t.svgtextmode["text-anchor"] != "start" {
						// check if string is RTL text
						if t.svgtextmode["text-anchor"] == "end" {
											if t.svgtextmode["rtl"] {
																	t.x += textlen
											} else {
																	t.x -= textlen
											}
						} else if t.svgtextmode["text-anchor"] == "middle" {
											if t.svgtextmode["rtl"] {
																	t.x += textlen / 2
											} else {
																	t.x -= textlen / 2
											}
						}
		}

		textrendermode := t.textrendermode
		textstrokewidth := t.textstrokewidth
		t.SetTextRenderingMode(t.svgtextmode["stroke"], true, false)
		if name == "text" {
						// store current coordinates
						tmpx = t.x
						tmpy = t.y
		}

		// print the text

		t.Cell(textlen, 0, text, 0, 0, "", false, "", 0, false, "L", "T")
		if name == "text" {
						// restore coordinates
						t.x = tmpx
						t.y = tmpy
		}

		// restore previous rendering mode

		t.textrendermode = textrendermode
		t.textstrokewidth = textstrokewidth
		t.svgtext = ""
		t.StopTransform()
		if !t.svgdefsmode {
						t.svgstyles = t.svgstyles[:len(t.svgstyles)-1]
		}

		break
		}
	default:
	}

}

func (t *TCPDF) segSVGContentHandler(parser interface{}, data string) {
		t.svgtext += data
}

func (t *TCPDF) getCachedFileContents(file string) string {
		if !t.fileContentCache[file] != nil {
				t.fileContentCache[file] = fileGetContents(file)
	}

	return t.fileContentCache[file]
}

func (t *TCPDF) fileExists(file string) bool {
		if t.fileContentCache[file] != nil || false != t.getImageBuffer(file) {
				return true
	}

	return file_exists(file)
}


// END OF TCPDF CLASS

// ============================================================+

// END OF FILE

// ============================================================+

func ternary(cond bool, a, b any) any {
	if cond { return a }; return b
}
	func Json_encode(data interface{}) string {
	jsons, err := json.Marshal(data)
	 if err != nil {
	return nil 
	} 
	return string(jsons)
}