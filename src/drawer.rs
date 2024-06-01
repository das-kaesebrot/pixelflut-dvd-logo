use std::{collections::VecDeque, sync::{atomic::{AtomicBool, Ordering}, Arc, Mutex}, thread::{self, JoinHandle, Thread}};

use tokio::net::TcpStream;

trait Drawer {
    fn new(threads: i32, stream: TcpStream) -> Self;
    fn run(&mut self);
    fn stop(&mut self);
    fn set_offset(&mut self, x: i16, y: i16);
}

pub struct MultiThreadedDrawer {
    threads: i32,
    offset_x: i16,
    offset_y: i16,
    stream: TcpStream,
    shared_deque: Arc<Mutex<VecDeque<i32>>>,
    stop_flag: Arc<AtomicBool>,

    children: Vec<JoinHandle<()>>,
}

impl Drawer for MultiThreadedDrawer {
    fn new(threads: i32, stream: TcpStream) -> Self {

        Self{threads, stream, offset_x: 0, offset_y: 0, shared_deque: Arc::new(Mutex::new(VecDeque::new())), stop_flag: Arc::new(AtomicBool::new(false)), children: vec![]}
    }

    fn run(&mut self) {
        for i in 0..self.threads {
            let shared_deque_clone = Arc::clone(&self.shared_deque);
            let stop_flag_clone = Arc::clone(&self.stop_flag);
            self.children.push(thread::spawn(move || { drawing_thread(i, shared_deque_clone, stop_flag_clone) } ));
        }
    }

    fn stop(&mut self) {
        self.stop_flag.store(true, Ordering::Relaxed);

        while let Some(child) = self.children.pop() {
            child.join().unwrap();
        }
    }

    fn set_offset(&mut self, x: i16, y: i16) {
        self.offset_x = x;
        self.offset_y = y;
    }
}

fn drawing_thread(index: i32, shared_deq: Arc<Mutex<VecDeque<i32>>>, stop_flag: Arc<AtomicBool>) {
    while !stop_flag.load(Ordering::Relaxed) {
        log::debug!("test");
    }
}