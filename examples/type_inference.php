<?php

class OrderSummary {
    private $customer;
    private $subtotal = 0.0;
    private $taxRate = 0.2;
    private $discounts = array();

    public function __construct($customer = "Guest", $taxRate = 0.2) {
        $this->customer = $customer;
        $this->taxRate = $taxRate;
    }

    public function addItem($price, $qty = 1) {
        $lineTotal = $price * $qty;
        $this->subtotal = $this->subtotal + $lineTotal;
        return $this->subtotal;
    }

    public function setDiscount(string $code, float $amount) {
        $this->discounts[$code] = $amount;
    }

    public function formatTotal() {
        $gross = $this->subtotal * (1.0 + $this->taxRate);
        $rounded = round($gross, 2);
        return strtoupper($this->customer) . ": " . $rounded;
    }
}

$order = new OrderSummary("Alice", 0.1);
$order->addItem(25.0, 2);
$order->addItem(10.0);
$order->setDiscount("WELCOME", 5.0);
echo $order->formatTotal();
