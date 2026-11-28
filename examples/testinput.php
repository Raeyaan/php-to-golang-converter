<?php

class Utils {
    public static function contains($haystack, $needle) {
        return strpos($haystack, $needle) !== false;
    }

    public static function generateNumbers($count = 5) {
        $numbers = array();
        for ($i = 1; $i <= $count; $i++) {
            $numbers[] = $i * 10;
        }
        return $numbers;
    }
}

class DataProcessor {
    public static $counter = 0;

    /**
     * @var string User name
     */
    public $name;

    /**
     * @var float
     */
    public $age;

    protected $config = array();
    private $status = "idle";

    public function __construct($name = "Guest", $age = 21.0) {
        $this->name = $name;
        $this->age = $age;
        self::$counter++;
    }

    public static function getCounter() {
        return self::$counter;
    }

    public function setConfig($key, $val) {
        $this->config[$key] = $val;
    }

    public function getConfig($key) {
        if (isset($this->config[$key])) {
            return $this->config[$key];
        }
        return "none";
    }

    /**
     * @param string $mode
     * @return string
     */
    public function describeMode($mode) {
        $label = "standard";
        switch ($mode) {
            case "fast":
                $label = "high-throughput";
                break;
            case "safe":
                $label = "validated";
                break;
            default:
                $label = "standard";
                break;
        }
        return strtoupper($label);
    }

    public function calculateStats($inputData) {
        if (empty($inputData) || !is_array($inputData)) {
            return 0.0;
        }
        $sum = 0.0;
        $min = 999999.0;
        foreach ($inputData as $num) {
            $val = floatval($num);
            $sum = $sum + $val;
            $min = ($val < $min) ? $val : $min;
        }
        $avg = round($sum / count($inputData), 2);
        return $avg + $min;
    }

    public function formatHeader($prefix) {
        $clean = str_replace("_", " ", $prefix);
        if (is_string($this->name) && Utils::contains($clean, "report")) {
            $this->status = "ready";
        }
        return $clean . " for " . $this->name . " [" . $this->status . "]";
    }
}

function testProcessor() {
    $proc = new DataProcessor("Raeyaan", 23.0);
    $proc->setConfig("env", "production");
    $nums = Utils::generateNumbers(4);
    $score = $proc->calculateStats($nums);
    $header = $proc->formatHeader("summary_report");
    $mode = $proc->describeMode("fast");
    $env = $proc->getConfig("env");
    return $header . " | mode=" . $mode . " | env=" . $env . " | score=" . $score . " | instances=" . DataProcessor::getCounter();
}

function main() {
    $result = testProcessor();
    echo $result;
}
