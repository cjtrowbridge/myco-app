package org.ebe.host;

import android.app.Activity;
import android.view.MotionEvent;
import android.view.inputmethod.InputMethodManager;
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
    private VoiceMemos memos;
    public String draftDir(){
        java.io.File dir=new java.io.File(getFilesDir(),"drafts");
        dir.mkdirs();
        return dir.getAbsolutePath();
    }
    EditText postField(){return controls.findViewWithTag("post-text");}
    public void voice(String command){runOnUiThread(()->memos.command(command));}
    @Override public void onRequestPermissionsResult(int code,String[] permissions,int[] results){
        super.onRequestPermissionsResult(code,permissions,results);
        if(code==42){
            boolean allowed=results.length>0 && results[0]==android.content.pm.PackageManager.PERMISSION_GRANTED;
            Mobilegame.action("voice-status", allowed ? "Access granted. Tap again to start" : "Microphone denied. Allow it in Android app permissions.");
        }
    }
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        Seq.setContext(getApplicationContext());
        int background = Color.rgb(15,18,28);
        getWindow().setStatusBarColor(background);
        controls = new FrameLayout(this);
        memos=new VoiceMemos(this);
        Mobilegame.start(this);
        game = new EbitenView(this) {
            // Ebiten 2.9 clears a touch on UP but ignores CANCEL. End a
            // cancelled pointer here while native buttons still receive CANCEL.
            @Override public boolean dispatchTouchEvent(MotionEvent event) {
                if (event.getActionMasked()!=MotionEvent.ACTION_CANCEL || event.getPointerCount()!=1)
                    return super.dispatchTouchEvent(event);
                MotionEvent up=MotionEvent.obtain(event);
                up.setAction(MotionEvent.ACTION_UP);
                try { return super.dispatchTouchEvent(up); }
                finally { up.recycle(); }
            }
            @Override protected void onErrorOnGameUpdate(Exception e) { throw new RuntimeException(e); }
        };
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(background);
        // Both siblings must use the same safe rectangle for drawing and hit testing.
        // Older Android versions fit the decor themselves. The editor shares the same safe area.
        if (Build.VERSION.SDK_INT >= 30) {
            getWindow().setDecorFitsSystemWindows(false);
            root.setOnApplyWindowInsetsListener((view, insets) -> {
                android.graphics.Insets edges = insets.getInsets(
                    WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout() | WindowInsets.Type.ime());
                view.setPadding(edges.left, edges.top, edges.right, edges.bottom);
                return insets;
            });
        }
        root.addView(game);
        root.addView(controls);
        getWindow().setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE);
        setContentView(root);
        root.requestApplyInsets();
        updates = new DevUpdates(this);
        updates.check("startup");
    }
    public void check(String reason) {
        runOnUiThread(()->updates.check(reason));
    }
    private boolean pullEnabled, mayPull, pulling;
    // During a drag, move the visible Android overlays with the canvas.
    // Release rebuilds all hit targets once at their final positions.
    public void pullOffset(long height) {
        runOnUiThread(()->{
            for(int i=0; i<controls.getChildCount(); i++) {
                android.view.View child=controls.getChildAt(i);
                if(child.getTag()==null) continue;
                String id=child.getTag().toString();
                if(id.equals("search") || id.equals("options") || id.startsWith("query:"))
                    child.setTranslationY(height*sy);
            }
        });
    }

    public void pullEnabled(boolean enabled){
        runOnUiThread(()->pullEnabled=enabled);
    }

    private void cancelTarget(MotionEvent event) {
        MotionEvent cancel=MotionEvent.obtain(event);
        cancel.setAction(MotionEvent.ACTION_CANCEL);
        super.dispatchTouchEvent(cancel);
        cancel.recycle();
    }

    private float startX, startY;
    private boolean tracking, swallowed, swipePending;

    // Rendering is on demand. A request can coincide with an in-progress
    // frame, so keep waking the renderer until the swipe itself is drawn.
    private void awaitSwipe() {
        if (!swipePending || !controls.isAttachedToWindow()) return;
        Mobilegame.requestFrame();
        controls.postOnAnimation(this::awaitSwipe);
    }

    public void swipeDrawn() {
        runOnUiThread(() -> controls.postOnAnimation(() -> swipePending = false));
    }

    @Override public boolean dispatchTouchEvent(MotionEvent e) {
        int action = e.getActionMasked();
        if (action == MotionEvent.ACTION_DOWN) {
            startX = e.getX();
            startY = e.getY();
            tracking = true;
            float top=controls.getTop();
            mayPull=pullEnabled && sy>0 && startY>=top+114*sy && startY<top+controls.getHeight()-80*sy;
            pulling=false;
            // Ignore the entire overlapping gesture, even if its UP comes
            // after the tab changes. Never replay it against the new controls.
            swallowed = swipePending;
        }
        if (swallowed) return true;
        if (e.getPointerCount()!=1 || action==MotionEvent.ACTION_CANCEL) {
            tracking=mayPull=false;
            if (pulling) {
                pulling=false;
                swallowed=true;
                Mobilegame.action("cancel-pull","");
                return true;
            }
        }
        float downward=e.getY()-startY;
        if (mayPull && !pulling) {
            float slop=android.view.ViewConfiguration.get(this).getScaledTouchSlop();
            float sideways=Math.abs(e.getX()-startX);
            if (downward < -slop || sideways>Math.max(slop,downward)) mayPull=false;
            else if (downward>slop && downward>1.5f*sideways) {
                cancelTarget(e);
                pulling=true;
                tracking=false;
            }
        }
        if (pulling) {
            boolean released=action==MotionEvent.ACTION_UP;
            Mobilegame.action(released ? "release" : "pull", Integer.toString((int)(downward/sy)));
            pulling=!released;
            return true;
        }
        if (tracking && (action == MotionEvent.ACTION_MOVE || action == MotionEvent.ACTION_UP)) {
            float dx = e.getX()-startX, dy = Math.abs(e.getY()-startY);
            float density = getResources().getDisplayMetrics().density;
            if (dy > 18*density && dy > Math.abs(dx)) tracking = false;
            if (tracking && Math.abs(dx) > Math.max(56*density, 2*dy)) {
                // Cancel the original target so lifting a swipe never clicks a button.
                cancelTarget(e);
                swallowed = true;
                swipePending = true;
                Mobilegame.action(dx < 0 ? "next" : "previous", "");
                controls.postOnAnimation(this::awaitSwipe);
                return true;
            }
        }
        return super.dispatchTouchEvent(e);
    }

    public void reset(long width,long height,String fields){
        runOnUiThread(()->{
            for(int i=controls.getChildCount()-1; i>=0; i--) {
                android.view.View child=controls.getChildAt(i);
                if (child instanceof EditText) {
                    if (fields.contains("|"+child.getTag()+"|")) continue;
                    if (child.hasFocus()) getSystemService(InputMethodManager.class)
                        .hideSoftInputFromWindow(child.getWindowToken(),0);
                }
                controls.removeViewAt(i);
            }
            back=false;
            sx=controls.getWidth()/(float)width;
            sy=controls.getHeight()/(float)height;
        });
    }

    private void editor(String id,String text,FrameLayout.LayoutParams params) {
        EditText existing=controls.findViewWithTag(id);
        if (existing!=null) {
            existing.setTranslationY(0);
            existing.setLayoutParams(params);
            return;
        }
        boolean search=id.startsWith("query:");
        EditText field=new EditText(this);
        field.setTag(id);
        boolean post=id.equals("post-text");
        field.setSingleLine(!post);
        if(post){
            field.setInputType(android.text.InputType.TYPE_CLASS_TEXT | android.text.InputType.TYPE_TEXT_FLAG_MULTI_LINE
                | android.text.InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
            field.setGravity(android.view.Gravity.TOP | android.view.Gravity.START);
            field.setImeOptions(android.view.inputmethod.EditorInfo.IME_FLAG_NO_EXTRACT_UI);
            field.setVerticalScrollBarEnabled(true);
        }
        field.setTextSize(16);
        field.setTextColor(Color.WHITE);
        field.setHintTextColor(0xffb2bed6);
        field.setHint(search ? "Search "+id.substring(6) : id.equals("post-text") ? "Write a post" : "Message");
        field.setFilters(new android.text.InputFilter[]{new android.text.InputFilter.LengthFilter(post ? 4096 : 140)});
        field.setText(text);
        field.setSelection(text.length());
        field.addTextChangedListener(new android.text.TextWatcher(){
            public void beforeTextChanged(CharSequence s,int start,int count,int after){}
            public void onTextChanged(CharSequence s,int start,int before,int count){}
            public void afterTextChanged(android.text.Editable s){Mobilegame.action(id,s.toString());}
        });
        controls.addView(field,params);
        if (search || id.equals("post-text")) {
            field.requestFocus();
            field.post(()->getSystemService(InputMethodManager.class).showSoftInput(field,0));
        }
    }

    public void button(String id,String label,long x,long y,long width,long height){
        runOnUiThread(()->{
            FrameLayout.LayoutParams params=new FrameLayout.LayoutParams(Math.round(width*sx),Math.round(height*sy));
            params.leftMargin=Math.round(x*sx);
            params.topMargin=Math.round(y*sy);
            if (id.equals("post-text") || id.startsWith("draft:") || id.startsWith("query:")) {
                editor(id,label,params);
                return;
            }
            Button button=new Button(this);
            button.setTag(id);
            button.setBackgroundColor(Color.TRANSPARENT);
            button.setContentDescription(label);
            String emoji=null;
            switch(id){
                case "search": emoji="🔍"; break;
                case "options": emoji="🗄️"; break;
                case "write": emoji="✏️"; break;
                case "drafts": emoji="📝"; break;
                case "dictate": emoji="🎤"; break;
                case "stop-dictation": emoji="⏹️"; break;
                case "voice": emoji="🎤"; break;
                case "camera": emoji="📷"; break;
                case "video": emoji="📹"; break;
            }
            if(id.startsWith("play:")){
                emoji="🔊";
                button.setGravity(android.view.Gravity.LEFT | android.view.Gravity.CENTER_VERTICAL);
            }
            if(emoji!=null){
                button.setPadding(0,0,0,0);
                button.setTextSize(22);
                button.setText(emoji);
            }
            button.setOnClickListener(view->{
                if(id.equals("camera") || id.equals("video")){
                    String action=id.equals("camera") ? android.provider.MediaStore.INTENT_ACTION_STILL_IMAGE_CAMERA
                        : android.provider.MediaStore.INTENT_ACTION_VIDEO_CAMERA;
                    try { startActivity(new android.content.Intent(action)); }
                    catch(android.content.ActivityNotFoundException | SecurityException e){
                        String cause=e instanceof SecurityException ? "Android blocked the camera. Check device restrictions." : "No camera app handles this mode. Enable a camera app.";
                        android.widget.Toast.makeText(this,cause,android.widget.Toast.LENGTH_LONG).show();
                    }
                    return;
                }
                Mobilegame.action(id,"");
                if (id.equals("send")) {
                    for(int i=0;i<controls.getChildCount();i++){
                        android.view.View child=controls.getChildAt(i);
                        if(child instanceof EditText && child.getTag().toString().startsWith("draft:")){
                            EditText input=(EditText)child;
                            if(!input.getText().toString().trim().isEmpty()) input.setText("");
                        }
                    }
                }
            });
            controls.addView(button,params);
            if(id.equals("back") || id.equals("cancel")) back=true;
        });
    }
    @Override public void onBackPressed(){if(back) Mobilegame.action("back","");else moveTaskToBack(true);}
    @Override protected void onPause(){memos.pause();updates.pause();game.suspendGame();super.onPause();}
    @Override protected void onResume(){super.onResume();memos.resume();if(game!=null)game.resumeGame();updates.resume();}
    @Override protected void onDestroy(){memos.close();updates.close();super.onDestroy();}
}
