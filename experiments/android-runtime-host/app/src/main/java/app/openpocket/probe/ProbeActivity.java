package app.openpocket.probe;

import android.app.Activity;
import android.os.Bundle;
import android.view.ViewGroup;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/** Experimental probe UI: version, prepare, start, health, stop. No chat UI. */
public class ProbeActivity extends Activity {
    private TextView status;
    private final ExecutorService executor = Executors.newSingleThreadExecutor();

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        int pad = 32;
        root.setPadding(pad, 64, pad, 24);
        TextView title = new TextView(this);
        title.setText("OpenPocket Runtime Host Probe");
        title.setTextSize(20);
        root.addView(title);
        TextView ver = new TextView(this);
        ver.setText("OpenCode " + ProbeRuntime.version() + " · ARM64 · probe only");
        root.addView(ver);
        status = new TextView(this);
        status.setText("status: idle");
        status.setTextSize(16);
        status.setPadding(0, 24, 0, 24);
        root.addView(status);
        addButton(root, "Prepare runtime", () -> ProbeRuntime.prepare(this));
        addButton(root, "Start", () -> ProbeRuntime.start(this));
        addButton(root, "Health", () -> ProbeRuntime.health(this));
        addButton(root, "Start Bridge", () -> ProbeRuntime.startBridge(this));
        addButton(root, "Bridge Health", () -> ProbeRuntime.bridgeHealth(this));
        addButton(root, "Stop Bridge", ProbeRuntime::stopBridge);
        addButton(root, "Stop", ProbeRuntime::stop);
        setContentView(root);
    }

    private void addButton(LinearLayout root, String label, FinalSupplier job) {
        Button b = new Button(this);
        b.setText(label);
        b.setLayoutParams(new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        b.setOnClickListener(v -> {
            set("working: " + label);
            executor.execute(() -> {
                String result;
                try { result = job.get(); } catch (Exception e) { result = "error: " + e.getMessage(); }
                final String r = result;
                runOnUiThread(() -> set(label + " -> " + r));
            });
        });
        root.addView(b);
    }

    private void set(String s) { status.setText("status: " + s); }

    @Override protected void onDestroy() {
        ProbeRuntime.stopBridge();
        ProbeRuntime.stop();
        executor.shutdownNow();
        super.onDestroy();
    }

    interface FinalSupplier { String get(); }
}
