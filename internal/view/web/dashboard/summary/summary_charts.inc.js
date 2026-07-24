window.initSummaryCharts = function (root = document) {
  const canvases = root.querySelectorAll ? root.querySelectorAll("canvas[data-summary-chart]") : [];
  canvases.forEach((canvas) => {
    const existing = Chart.getChart(canvas);
    if (existing) existing.destroy();
    const type = canvas.dataset.summaryChart;
    const chartLabels = {
      en: ["Successful", "Failed", "Running"], ca: ["Correctes", "Fallides", "En curs"],
      es: ["Correctas", "Fallidas", "En curso"], fr: ["Réussies", "Échouées", "En cours"],
      it: ["Riusciti", "Non riusciti", "In corso"], zh: ["成功", "失败", "运行中"],
      ru: ["Успешно", "С ошибкой", "Выполняется"], pt: ["Concluídos", "Falharam", "Em execução"],
    };
    const translated = chartLabels[window.getLanguage?.()] || chartLabels.en;
    const labels = { successful: translated[0], failed: translated[1], running: translated[2] };
    const data = JSON.parse(canvas.dataset.chartData || "{}");
    const common = {
      responsive: true,
      maintainAspectRatio: false,
      interaction: { mode: "index", intersect: false },
      plugins: {
        legend: { position: "bottom", labels: { usePointStyle: true, boxWidth: 8, padding: 18 } },
        tooltip: { padding: 12, cornerRadius: 12, usePointStyle: true },
      },
    };
    if (type === "activity") {
      new Chart(canvas, {
        type: "bar",
        data: {
          labels: data.labels,
          datasets: [
            { label: labels.successful, data: data.success, backgroundColor: "#2476f3", borderRadius: 7, maxBarThickness: 18 },
            { label: labels.failed, data: data.failed, backgroundColor: "#ff7448", borderRadius: 7, maxBarThickness: 18 },
            { label: labels.running, data: data.running, backgroundColor: "#45b8f5", borderRadius: 7, maxBarThickness: 18 },
          ],
        },
        options: { ...common, scales: { x: { stacked: true, grid: { display: false } }, y: { stacked: true, beginAtZero: true, ticks: { precision: 0 }, grid: { color: "rgba(120,130,145,.12)" } } } },
      });
    }
    if (type === "growth") {
      new Chart(canvas, {
        type: "line",
        data: { labels: data.labels, datasets: [{ label: "Backup data", data: data.values, borderColor: "#ff7448", backgroundColor: "rgba(255,116,72,.16)", fill: true, tension: .35, pointRadius: 4, pointHoverRadius: 7 }] },
        options: { ...common, scales: { x: { grid: { display: false } }, y: { beginAtZero: true, ticks: { callback: (value) => { const units = ["B","KB","MB","GB","TB"]; let v = Number(value), i = 0; while (v >= 1024 && i < units.length - 1) { v /= 1024; i++; } return v.toFixed(v >= 10 ? 0 : 1) + " " + units[i]; } }, grid: { color: "rgba(120,130,145,.12)" } } } },
      });
    }
    if (type === "status") {
      new Chart(canvas, {
        type: "doughnut",
        data: {
          labels: [labels.successful, labels.failed, labels.running],
          datasets: [{ data: [data.success, data.failed, data.running], backgroundColor: ["#2476f3", "#ff7448", "#45b8f5"], borderWidth: 0, hoverOffset: 8 }],
        },
        options: { ...common, cutout: "72%" },
      });
    }
  });
};

document.addEventListener("DOMContentLoaded", () => window.initSummaryCharts(document));
document.addEventListener("htmx:load", (event) => window.initSummaryCharts(event.detail.elt));
window.addEventListener("language:changed", () => window.initSummaryCharts(document));
