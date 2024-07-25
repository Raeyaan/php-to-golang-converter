<?php

class TCPDF_SAMPLE extends TCPDF {
    // Property declaration
    protected $header_logo = 'logo.png';
    public $footer_text = 'Sample Footer';

    // Constructor
    public function __construct() {
        parent::__construct();
        $this->SetCreator('TCPDF Sample');
        $this->SetAuthor('John Doe');
        $this->SetTitle('TCPDF Sample Document');
    }

    // Header method
    public function Header() {
        if ($this->header_logo) {
            $this->Image($this->header_logo, 10, 10, 30);
        }
        $this->SetFont('helvetica', 'B', 20);
        $this->Cell(0, 15, 'Sample Document Header', 0, false, 'C', 0, '', 0, false, 'M', 'M');
    }

    // Footer method
    public function Footer() {
        $this->SetY(-15);
        $this->SetFont('helvetica', 'I', 8);
        $this->Cell(0, 10, $this->footer_text, 0, false, 'C');
    }

    // Sample method to add content
    public function addSampleContent() {
        $this->AddPage();

        $this->SetFont('times', '', 12);
        $this->Write(0, 'Welcome to TCPDF Sample!', '', 0, 'L', true, 0, false, false, 0);

        $this->Ln(10);

        for ($i = 1; $i <= 5; $i++) {
            $this->Cell(0, 10, "This is line number $i", 0, 1);
        }

        if ($this->getPage() == 1) {
            $this->SetFont('', 'B', 14);
            $this->Cell(0, 10, 'This text only appears on the first page!', 0, 1, 'C');
        }

        $this->SetFont('', '', 12);
        $this->Write(0, 'End of the sample content.', '', 0, 'L', true, 0, false, false, 0);
    }
}

// Usage
$pdf = new TCPDF_SAMPLE();
$pdf->addSampleContent();
$pdf->Output('sample.pdf', 'F');

echo "PDF file generated successfully!";