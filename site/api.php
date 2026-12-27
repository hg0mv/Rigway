<?php
// Rigway's signalling: passes one offer from a phone to a station and one
// answer back. It sees neither the pairing secret nor anything the two later
// say to each other. No database: short-lived files in data/.
declare(strict_types=1);

const MAX_BODY = 16384;
const MAX_WAITING = 5;   // offers waiting for one station

$ttl = (int) (getenv('RIGWAY_TTL') ?: 60);
$rate = (int) (getenv('RIGWAY_RATE') ?: 120); // requests per minute per address
// Addresses share a fixed number of counters and all messages a fixed number
// of files, so that nobody fills the disk, however many addresses they have.
$buckets = (int) (getenv('RIGWAY_BUCKETS') ?: 1024);
$maxFiles = (int) (getenv('RIGWAY_MAX_FILES') ?: 2000);
$dir = __DIR__ . '/data';

// Each file starts with this, so that asking the web server for one shows
// nothing even where .htaccess is ignored.
const GUARD = "<?php exit; ?>\n";

function done(int $code, array $body = []): never
{
    http_response_code($code);
    header('Content-Type: application/json');
    header('Cache-Control: no-store');
    echo json_encode((object) $body);
    exit;
}

function token(string $name): string
{
    $v = $_GET[$name] ?? '';
    if (!is_string($v) || !preg_match('/^[A-Za-z0-9_-]{22}$/D', $v)) {
        done(400);
    }
    return $v;
}

function body(): array
{
    $raw = (string) file_get_contents('php://input', false, null, 0, MAX_BODY + 1);
    if (strlen($raw) > MAX_BODY) {
        done(413);
    }
    $v = json_decode($raw, true);
    if (!is_array($v) || !is_string($v['sdp'] ?? null) || !is_string($v['mac'] ?? null)) {
        done(400);
    }
    return ['v' => (int) ($v['v'] ?? 0), 'sdp' => $v['sdp'], 'mac' => $v['mac']];
}

function store(string $path, array $value): void
{
    $tmp = $path . '.' . bin2hex(random_bytes(6)) . '.tmp';
    if (file_put_contents($tmp, GUARD . json_encode($value)) === false || !rename($tmp, $path)) {
        done(500);
    }
}

// take reads a file and removes it; only one caller gets it.
function take(string $path): ?array
{
    $mine = $path . '.' . bin2hex(random_bytes(6)) . '.tmp';
    if (!@rename($path, $mine)) {
        return null;
    }
    $v = json_decode(substr((string) file_get_contents($mine), strlen(GUARD)), true);
    unlink($mine);
    return is_array($v) ? $v : null;
}

// caller is the address, or for IPv6 its /64: that much one subscriber has.
function caller(): string
{
    $a = (string) ($_SERVER['REMOTE_ADDR'] ?? '');
    $bin = @inet_pton($a);
    return $bin !== false && strlen($bin) === 16 ? bin2hex(substr($bin, 0, 8)) : $a;
}

function limit(string $dir, int $rate, int $buckets): void
{
    // No address is stored, only a counter that many addresses could share.
    $who = hexdec(substr(hash('sha256', caller() . gmdate('Y-m-d')), 0, 8)) % $buckets;
    $f = fopen("$dir/rate.$who.php", 'c+');
    if ($f === false || !flock($f, LOCK_EX)) {
        done(500);
    }
    $v = json_decode(substr((string) stream_get_contents($f), strlen(GUARD)), true);
    $minute = intdiv(time(), 60);
    $n = is_array($v) && ($v['m'] ?? 0) === $minute ? $v['n'] + 1 : 1;
    ftruncate($f, 0);
    rewind($f);
    fwrite($f, GUARD . json_encode(['m' => $minute, 'n' => $n]));
    fclose($f);
    if ($n > $rate) {
        done(429);
    }
}

if (!is_dir($dir) && !@mkdir($dir, 0700) && !is_dir($dir)) {
    done(500);
}
foreach (glob("$dir/*") ?: [] as $file) {
    $age = time() - (int) @filemtime($file);
    if ($age > (str_starts_with(basename($file), 'rate.') ? 120 : $ttl)) {
        @unlink($file);
    }
}
// A request that asks for nothing leaves nothing behind.
$action = $_GET['a'] ?? '';
$post = $_SERVER['REQUEST_METHOD'] === 'POST';
$station = token('station');
if (!in_array($action, ['offer', 'poll', 'answer'], true)) {
    done(400);
}
limit($dir, $rate, $buckets);

if ($action === 'offer' && $post) {
    $offer = body();
    if (count(glob("$dir/$station.*.offer.php") ?: []) >= MAX_WAITING || count(glob("$dir/*") ?: []) - count(glob("$dir/rate.*") ?: []) >= $maxFiles) {
        done(429);
    }
    $sid = rtrim(strtr(base64_encode(random_bytes(16)), '+/', '-_'), '=');
    store("$dir/$station.$sid.offer.php", $offer);
    done(200, ['sid' => $sid]);
}
if ($action === 'poll' && !$post) {
    foreach (glob("$dir/$station.*.offer.php") ?: [] as $file) {
        $offer = take($file);
        if ($offer === null) {
            continue;
        }
        $sid = explode('.', basename($file))[1];
        store("$dir/$station.$sid.taken.php", []);
        done(200, ['sid' => $sid, 'offer' => $offer]);
    }
    done(200);
}
if ($action === 'answer') {
    $sid = token('sid');
    if ($post) {
        $answer = body();
        if (take("$dir/$station.$sid.taken.php") === null) {
            done(404);
        }
        store("$dir/$station.$sid.answer.php", $answer);
        done(200);
    }
    $answer = take("$dir/$station.$sid.answer.php");
    done(200, $answer === null ? [] : ['answer' => $answer]);
}
done(400);
