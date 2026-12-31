package org.ebe.host;

import android.app.Activity;
import android.app.AlertDialog;
import android.os.Build;
import android.os.Bundle;
import android.graphics.Color;
import android.view.WindowInsets;
import android.view.WindowManager;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import org.ebe.mobilegame.EbitenView;
import org.ebe.mobilegame.Mobilegame;
import org.ebe.mobilegame.Host;
import go.Seq;

public class MainActivity extends Activity implements Host {
    private EbitenView game;
    private FrameLayout controls;
    private float sx, sy;
    private boolean back;
    private DevUpdates updates;
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        Seq.setContext(getApplicationContext());
        int background = Color.rgb(15,18,28);
        getWindow().setStatusBarColor(background);
        controls = new FrameLayout(this);
        Mobilegame.start(this);
        game = new EbitenView(this) {
            @Override protected void onErrorOnGameUpdate(Exception e) { throw new RuntimeException(e); }
        };
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(background);
        // Both siblings must use the same safe rectangle for drawing and hit testing.
        // Older Android versions fit the decor themselves. The draft dialog owns its IME.
        if (Build.VERSION.SDK_INT >= 30) {
            getWindow().setDecorFitsSystemWindows(false);
            root.setOnApplyWindowInsetsListener((view, insets) -> {
                android.graphics.Insets edges = insets.getInsets(
                    WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
                view.setPadding(edges.left, edges.top, edges.right, edges.bottom);
                return insets;
            });
        }
        root.addView(game);
        root.addView(controls);
        setContentView(root);
        root.requestApplyInsets();
        updates = new DevUpdates(this);
        updates.check("startup");
    }
    public void check(String reason) {
        runOnUiThread(()->updates.check(reason));
    }
    public void reset(long width,long height){
        runOnUiThread(()->{
            controls.removeAllViews();
            back=false;
            sx=controls.getWidth()/(float)width;
            sy=controls.getHeight()/(float)height;
        });
    }
    public void button(String id,String label,long x,long y,long width,long height){
        runOnUiThread(()->{
            Button button=new Button(this);
            button.setBackgroundColor(Color.TRANSPARENT);
            button.setContentDescription(label);
            button.setOnClickListener(view->Mobilegame.action(id,""));
            FrameLayout.LayoutParams params=new FrameLayout.LayoutParams(Math.round(width*sx),Math.round(height*sy));
            params.leftMargin=Math.round(x*sx);
            params.topMargin=Math.round(y*sy);
            controls.addView(button,params);
            if(id.equals("back")) back=true;
        });
    }
    public void edit(String id,String text){
        runOnUiThread(()->{
            EditText field=new EditText(this);
            field.setFilters(new android.text.InputFilter[]{new android.text.InputFilter.LengthFilter(140)});
            field.setText(text);
            field.setSelection(text.length());
            field.setHint("Write a sample message");
            AlertDialog dialog=new AlertDialog.Builder(this).setTitle("Local draft").setView(field)
                .setPositiveButton("Keep draft",(d,w)->Mobilegame.action("draft:"+id,field.getText().toString()))
                .setNegativeButton("Cancel",null).create();
            field.requestFocus();
            dialog.getWindow().setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_STATE_ALWAYS_VISIBLE
                | WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE);
            dialog.show();
        });
    }
    @Override public void onBackPressed(){if(back) Mobilegame.action("back","");else moveTaskToBack(true);}
    @Override protected void onPause(){updates.pause();game.suspendGame();super.onPause();}
    @Override protected void onResume(){super.onResume();if(game!=null)game.resumeGame();updates.resume();}
    @Override protected void onDestroy(){updates.close();super.onDestroy();}
}
