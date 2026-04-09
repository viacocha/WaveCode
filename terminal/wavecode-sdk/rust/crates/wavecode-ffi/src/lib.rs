use std::ffi::CString;
use std::os::raw::c_char;

#[no_mangle]
pub extern "C" fn wavecode_version() -> *mut c_char {
    CString::new("0.1.0")
        .expect("static version string should not contain NUL")
        .into_raw()
}
