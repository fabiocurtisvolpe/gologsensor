import http from 'k6/http';
import { sleep } from 'k6';

export let options = {
    stages: [
        { duration: '10s', target: 500 },
        { duration: '10s', target: 1500 },
        { duration: '10s', target: 3000 },
        { duration: '10s', target: 0 },
    ],
};

// contador global de sensores
let sensorCounter = 0;

function generatePayload() {
    sensorCounter++;

    // MAC gerado dinamicamente (12 chars hex)
    const mac = "AABBCCDDEEFF";

    // data/hora no formato YYYYMMDDHHMMSS
    const now = new Date();
    const dataHora =
        now.getFullYear().toString() +
        String(now.getMonth() + 1).padStart(2, "0") +
        String(now.getDate()).padStart(2, "0") +
        String(now.getHours()).padStart(2, "0") +
        String(now.getMinutes()).padStart(2, "0") +
        String(now.getSeconds()).padStart(2, "0");

    // sensores incrementais
    const s1 = String(sensorCounter).padStart(10, "0");
    const s2 = String(sensorCounter).padStart(10, "0");
    const s3 = String(sensorCounter).padStart(10, "0");

    return `#${mac}${dataHora}S1${s1}S2${s2}S3${s3}`;
}

export default function () {
    const payload = JSON.stringify({ payload: generatePayload() });

    const headers = { "Content-Type": "application/json" };

    http.post("http://localhost:8080/logs", payload, { headers });

    sleep(0.02);
}
