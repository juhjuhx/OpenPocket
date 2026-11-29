package app.openpocket.client;

import android.app.Activity;
import android.app.AlertDialog;
import android.os.Bundle;
import android.content.Intent;
import android.net.Uri;
import android.text.InputType;
import android.webkit.*;
import android.widget.*;
import android.view.ViewGroup;

/** Connected client only. No native runtime, no TLS bypass, no JavaScript bridge. */
public class MainActivity extends Activity {
 private WebView web;
 private Uri origin;
 private ValueCallback<Uri[]> files;
 private static final int PICK=101;
 @Override public void onCreate(Bundle state){super.onCreate(state); connect();}
 private void connect(){
  LinearLayout l=new LinearLayout(this);l.setOrientation(LinearLayout.VERTICAL);l.setPadding(32,48,32,24);
  TextView title=new TextView(this);title.setText("OpenPocket · 連接私人工作台");title.setTextSize(22);l.addView(title);
  EditText field=new EditText(this);field.setHint("https://your-private-host:8787");field.setInputType(InputType.TYPE_CLASS_TEXT|InputType.TYPE_TEXT_VARIATION_URI);l.addView(field);
  Button b=new Button(this);b.setText("連接");l.addView(b);setContentView(l);b.setOnClickListener(v->{Uri u=Uri.parse(field.getText().toString().trim());if(!"https".equals(u.getScheme())||u.getHost()==null||u.getUserInfo()!=null||u.getQuery()!=null||u.getFragment()!=null||!(u.getPath()==null||u.getPath().isEmpty()||u.getPath().equals("/"))){field.setError("請輸入 HTTPS 服務位址");return;}origin=u;open();});
 }
 private boolean same(Uri u){return "https".equals(u.getScheme())&&origin.getHost().equalsIgnoreCase(u.getHost())&&(u.getPort()==-1?443:u.getPort())==(origin.getPort()==-1?443:origin.getPort())&&u.getUserInfo()==null;}
 private void open(){
  web=new WebView(this);setContentView(web);WebSettings s=web.getSettings();s.setJavaScriptEnabled(true);s.setDomStorageEnabled(true);s.setAllowFileAccess(false);s.setAllowContentAccess(false);s.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
  web.setWebViewClient(new WebViewClient(){
   @Override public boolean shouldOverrideUrlLoading(WebView v,WebResourceRequest r){return !same(r.getUrl());}
   @Override public void onReceivedHttpAuthRequest(WebView v,HttpAuthHandler h,String host,String realm){if(!origin.getHost().equalsIgnoreCase(host)){h.cancel();return;}EditText p=new EditText(MainActivity.this);p.setInputType(InputType.TYPE_CLASS_TEXT|InputType.TYPE_TEXT_VARIATION_PASSWORD);new AlertDialog.Builder(MainActivity.this).setTitle("私人工作台密碼").setView(p).setPositiveButton("登入",(d,w)->h.proceed("pocket",p.getText().toString())).setNegativeButton("取消",(d,w)->h.cancel()).setOnCancelListener(d->h.cancel()).show();}
  });
  web.setWebChromeClient(new WebChromeClient(){@Override public boolean onShowFileChooser(WebView w,ValueCallback<Uri[]> c,FileChooserParams p){if(files!=null)files.onReceiveValue(null);files=c;try{startActivityForResult(p.createIntent(),PICK);return true;}catch(Exception e){files.onReceiveValue(null);files=null;return false;}}});
  web.loadUrl(origin.toString());
 }
 @Override protected void onActivityResult(int request,int result,Intent data){super.onActivityResult(request,result,data);if(request==PICK&&files!=null){files.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(result,data));files=null;}}
 @Override public void onBackPressed(){if(web!=null&&web.canGoBack())web.goBack();else if(web!=null){web.destroy();web=null;connect();}else super.onBackPressed();}
 @Override protected void onDestroy(){if(files!=null){files.onReceiveValue(null);files=null;}if(web!=null)web.destroy();super.onDestroy();}
}
